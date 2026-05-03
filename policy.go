package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type dwordSetting struct {
	name  string
	value uint32
}

type registryDWORD struct {
	exists bool
	value  uint64
	kind   uint32
	err    error
}

type serviceInfo struct {
	state     string
	startType string
	err       error
}

func disableAutomaticUpdatesPolicy() error {
	if err := setPolicyValues([]dwordSetting{{name: valueNoAutoUpdate, value: 1}}); err != nil {
		return err
	}
	return deletePolicyValues([]string{valueAUOptions})
}

func enableAutomaticUpdatesPolicy() error {
	if err := setPolicyValues([]dwordSetting{{name: valueNoAutoUpdate, value: 0}}); err != nil {
		return err
	}
	return deletePolicyValues([]string{valueAUOptions})
}

func setNotifyOnlyPolicy() error {
	return setPolicyValues([]dwordSetting{
		{name: valueNoAutoUpdate, value: 0},
		{name: valueAUOptions, value: 2},
	})
}

func disableNotifyOnlyPolicy() error {
	if err := setPolicyValues([]dwordSetting{{name: valueNoAutoUpdate, value: 0}}); err != nil {
		return err
	}
	return deletePolicyValues([]string{valueAUOptions})
}

func disableAutoRestartPolicy() error {
	return setPolicyValues([]dwordSetting{
		{name: valueNoAutoRebootWithLoggedOnUsers, value: 1},
		{name: valueAlwaysAutoRebootAtScheduledTime, value: 0},
	})
}

func enableAutoRestartPolicy() error {
	if err := setPolicyValues([]dwordSetting{{name: valueNoAutoRebootWithLoggedOnUsers, value: 0}}); err != nil {
		return err
	}
	return deletePolicyValues([]string{valueAlwaysAutoRebootAtScheduledTime})
}

func clearLocalPolicies() error {
	return deletePolicyValues([]string{
		valueNoAutoUpdate,
		valueAUOptions,
		valueNoAutoRebootWithLoggedOnUsers,
		valueAlwaysAutoRebootAtScheduledTime,
	})
}

func setPolicyValues(values []dwordSetting) error {
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, auPolicyPath, registry.SET_VALUE)
	if err != nil {
		return addAdminHint(fmt.Errorf(t("HKLM\\%s を開けません: %w", "cannot open HKLM\\%s: %w"), auPolicyPath, err))
	}
	defer key.Close()

	for _, setting := range values {
		if err := key.SetDWordValue(setting.name, setting.value); err != nil {
			return addAdminHint(fmt.Errorf(t("HKLM\\%s\\%s を設定できません: %w", "cannot set HKLM\\%s\\%s: %w"), auPolicyPath, setting.name, err))
		}
	}

	return nil
}

func deletePolicyValues(names []string) error {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, auPolicyPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return addAdminHint(fmt.Errorf(t("HKLM\\%s を開けません: %w", "cannot open HKLM\\%s: %w"), auPolicyPath, err))
	}
	defer key.Close()

	for _, name := range names {
		if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return addAdminHint(fmt.Errorf(t("HKLM\\%s\\%s を削除できません: %w", "cannot delete HKLM\\%s\\%s: %w"), auPolicyPath, name, err))
		}
	}

	return nil
}

func buildStatusText() string {
	var b strings.Builder

	fmt.Fprintf(&b, "%s\r\n", appTitle)
	fmt.Fprintf(&b, "%s\r\n\r\n", t("対象: Windows Server / Windows 11 のローカルコンピューターポリシー", "Target: Local computer policy for Windows Server / Windows 11"))

	fmt.Fprintf(&b, "OS: %s\r\n", windowsVersionText())
	if isElevated() {
		fmt.Fprintf(&b, "%s\r\n", t("実行権限: 管理者", "Privilege: Administrator"))
	} else {
		fmt.Fprintf(&b, "%s\r\n", t("実行権限: 標準ユーザー (設定変更には管理者権限が必要です)", "Privilege: Standard user (Administrator privileges are required to change settings)"))
	}

	service := queryWindowsUpdateService()
	if service.err != nil {
		fmt.Fprintf(&b, t("Windows Update サービス: 取得失敗 (%v)\r\n", "Windows Update service: failed to read (%v)\r\n"), service.err)
	} else {
		fmt.Fprintf(&b, t("Windows Update サービス: %s / 起動種類: %s\r\n", "Windows Update service: %s / Start type: %s\r\n"), service.state, service.startType)
	}

	fmt.Fprintf(&b, "\r\n%s\r\n", t("現在のローカルポリシー:", "Current local policies:"))
	appendPolicyLine(&b, valueNoAutoUpdate, t("1=自動更新無効, 0=自動更新有効", "1=automatic updates disabled, 0=automatic updates enabled"))
	appendPolicyLine(&b, valueAUOptions, t("2=ダウンロード前に通知", "2=notify before download"))
	appendPolicyLine(&b, valueNoAutoRebootWithLoggedOnUsers, t("1=ログオン中ユーザーがいる場合は自動再起動しない", "1=do not auto-restart when a user is logged on"))
	appendPolicyLine(&b, valueAlwaysAutoRebootAtScheduledTime, t("0=スケジュール時刻の強制自動再起動を無効", "0=disable forced auto-restart at scheduled time"))

	fmt.Fprintf(&b, "\r\n%s\r\n", t("判定:", "Summary:"))
	fmt.Fprintf(&b, "%s: %s\r\n", t("自動更新", "Automatic updates"), automaticUpdateSummary())
	fmt.Fprintf(&b, "%s: %s\r\n", t("通知のみ", "Notify only"), notifyOnlySummary())
	fmt.Fprintf(&b, "%s: %s\r\n", t("自動再起動", "Automatic restart"), autoRestartSummary())

	if lastOperationMessage != "" {
		fmt.Fprintf(&b, "\r\n%s\r\n%s\r\n", t("直近の操作:", "Last operation:"), lastOperationMessage)
	}

	fmt.Fprintf(&b, "\r\n%s\r\n", t("注意:", "Notes:"))
	fmt.Fprintf(&b, t("このツールは HKLM\\%s のローカルポリシー値を操作します。\r\n", "This tool modifies local policy values under HKLM\\%s.\r\n"), auPolicyPath)
	fmt.Fprintf(&b, "%s\r\n", t("ドメインGPOやMDMで管理されている端末では、組織側の設定で上書きされる場合があります。", "Domain GPO or MDM-managed devices may overwrite these settings."))
	fmt.Fprintf(&b, "%s\r\n", t("Windows Update サービス自体は無効化しません。更新機能を壊さず、自動更新/自動再起動のポリシーだけを制御します。", "This tool does not disable the Windows Update service itself. It only controls automatic update and automatic restart policies without breaking update functionality."))

	return b.String()
}

func appendPolicyLine(b *strings.Builder, name, explanation string) {
	value := readPolicyDWORD(name)
	if value.err != nil {
		fmt.Fprintf(b, t("- %s: 取得失敗 (%v) - %s\r\n", "- %s: failed to read (%v) - %s\r\n"), name, value.err, explanation)
		return
	}
	if !value.exists {
		fmt.Fprintf(b, t("- %s: 未構成 - %s\r\n", "- %s: not configured - %s\r\n"), name, explanation)
		return
	}
	if value.kind != registry.DWORD && value.kind != registry.QWORD {
		fmt.Fprintf(b, t("- %s: %d (型が想定外: %d) - %s\r\n", "- %s: %d (unexpected type: %d) - %s\r\n"), name, value.value, value.kind, explanation)
		return
	}
	fmt.Fprintf(b, "- %s: %d - %s\r\n", name, value.value, explanation)
}

func automaticUpdateSummary() string {
	noAuto := readPolicyDWORD(valueNoAutoUpdate)
	if noAuto.err != nil {
		return t("状態を取得できません", "Unable to read status")
	}
	if noAuto.exists {
		switch noAuto.value {
		case 1:
			return t("無効化されています", "Disabled")
		case 0:
			return t("有効です", "Enabled")
		}
	}
	return t("未構成です (Windows既定または組織ポリシーに従います)", "Not configured (follows Windows defaults or organization policy)")
}

func notifyOnlySummary() string {
	noAuto := readPolicyDWORD(valueNoAutoUpdate)
	auOptions := readPolicyDWORD(valueAUOptions)
	if noAuto.err != nil || auOptions.err != nil {
		return t("状態を取得できません", "Unable to read status")
	}
	if noAuto.exists && noAuto.value == 1 {
		return t("無効です (自動更新が無効)", "Disabled (automatic updates are disabled)")
	}
	if auOptions.exists && auOptions.value == 2 {
		return t("有効です", "Enabled")
	}
	return t("無効です", "Disabled")
}

func autoRestartSummary() string {
	noReboot := readPolicyDWORD(valueNoAutoRebootWithLoggedOnUsers)
	forcedReboot := readPolicyDWORD(valueAlwaysAutoRebootAtScheduledTime)
	if noReboot.err != nil || forcedReboot.err != nil {
		return t("状態を取得できません", "Unable to read status")
	}

	if noReboot.exists && noReboot.value == 1 {
		if forcedReboot.exists && forcedReboot.value == 1 {
			return t("一部抑止されていますが、スケジュール時刻の強制再起動が有効です", "Partially suppressed, but forced restart at the scheduled time is enabled")
		}
		return t("抑止されています", "Suppressed")
	}
	if noReboot.exists && noReboot.value == 0 {
		return t("有効です", "Enabled")
	}

	return t("未構成です", "Not configured")
}

func automaticUpdatesDisabled() bool {
	noAuto := readPolicyDWORD(valueNoAutoUpdate)
	return noAuto.err == nil && noAuto.exists && noAuto.value == 1
}

func notifyOnlyEnabled() bool {
	noAuto := readPolicyDWORD(valueNoAutoUpdate)
	auOptions := readPolicyDWORD(valueAUOptions)
	return noAuto.err == nil && auOptions.err == nil && (!noAuto.exists || noAuto.value != 1) && auOptions.exists && auOptions.value == 2
}

func autoRestartDisabled() bool {
	noReboot := readPolicyDWORD(valueNoAutoRebootWithLoggedOnUsers)
	forcedReboot := readPolicyDWORD(valueAlwaysAutoRebootAtScheduledTime)
	return noReboot.err == nil && forcedReboot.err == nil && noReboot.exists && noReboot.value == 1 && (!forcedReboot.exists || forcedReboot.value != 1)
}

func readPolicyDWORD(name string) registryDWORD {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, auPolicyPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return registryDWORD{}
		}
		return registryDWORD{err: err}
	}
	defer key.Close()

	value, kind, err := key.GetIntegerValue(name)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return registryDWORD{}
		}
		return registryDWORD{err: err}
	}

	return registryDWORD{exists: true, value: value, kind: kind}
}

func windowsVersionText() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, ntVersionPath, registry.QUERY_VALUE)
	if err != nil {
		return t("取得失敗: ", "Failed to read: ") + err.Error()
	}
	defer key.Close()

	productName := readRegString(key, "ProductName")
	displayVersion := readRegString(key, "DisplayVersion")
	if displayVersion == "" {
		displayVersion = readRegString(key, "ReleaseId")
	}
	build := readRegString(key, "CurrentBuild")
	ubr, _, ubrErr := key.GetIntegerValue("UBR")

	if buildNumber, err := strconv.Atoi(build); err == nil && buildNumber >= 22000 && strings.Contains(productName, "Windows 10") && !strings.Contains(productName, "Server") {
		productName = strings.Replace(productName, "Windows 10", "Windows 11", 1)
	}

	parts := []string{}
	if productName != "" {
		parts = append(parts, productName)
	}
	if displayVersion != "" {
		parts = append(parts, "Version "+displayVersion)
	}
	if build != "" {
		if ubrErr == nil {
			parts = append(parts, fmt.Sprintf("Build %s.%d", build, ubr))
		} else {
			parts = append(parts, "Build "+build)
		}
	}

	if len(parts) == 0 {
		return "Windows"
	}
	return strings.Join(parts, " / ")
}

func readRegString(key registry.Key, name string) string {
	value, _, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}
	return value
}

func queryWindowsUpdateService() serviceInfo {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return serviceInfo{err: err}
	}
	defer windows.CloseServiceHandle(scm)

	serviceName := mustUTF16Ptr("wuauserv")
	serviceHandle, err := windows.OpenService(scm, serviceName, windows.SERVICE_QUERY_STATUS|windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return serviceInfo{err: err}
	}
	defer windows.CloseServiceHandle(serviceHandle)

	info := serviceInfo{}
	var status windows.SERVICE_STATUS_PROCESS
	var needed uint32
	if err := windows.QueryServiceStatusEx(serviceHandle, windows.SC_STATUS_PROCESS_INFO, (*byte)(unsafe.Pointer(&status)), uint32(unsafe.Sizeof(status)), &needed); err != nil {
		info.err = err
		return info
	}
	info.state = serviceStateText(status.CurrentState)

	needed = 0
	err = windows.QueryServiceConfig(serviceHandle, nil, 0, &needed)
	if err != windows.ERROR_INSUFFICIENT_BUFFER || needed == 0 {
		info.startType = t("取得失敗", "Failed to read")
		return info
	}
	buffer := make([]byte, needed)
	config := (*windows.QUERY_SERVICE_CONFIG)(unsafe.Pointer(&buffer[0]))
	if err := windows.QueryServiceConfig(serviceHandle, config, needed, &needed); err != nil {
		info.startType = t("取得失敗", "Failed to read")
		return info
	}
	info.startType = serviceStartTypeText(config.StartType)

	return info
}

func serviceStateText(state uint32) string {
	switch state {
	case windows.SERVICE_STOPPED:
		return t("停止", "Stopped")
	case windows.SERVICE_START_PENDING:
		return t("開始中", "Start pending")
	case windows.SERVICE_STOP_PENDING:
		return t("停止中", "Stop pending")
	case windows.SERVICE_RUNNING:
		return t("実行中", "Running")
	case windows.SERVICE_CONTINUE_PENDING:
		return t("再開中", "Continue pending")
	case windows.SERVICE_PAUSE_PENDING:
		return t("一時停止中", "Pause pending")
	case windows.SERVICE_PAUSED:
		return t("一時停止", "Paused")
	default:
		return fmt.Sprintf(t("不明(%d)", "Unknown(%d)"), state)
	}
}

func serviceStartTypeText(startType uint32) string {
	switch startType {
	case windows.SERVICE_AUTO_START:
		return t("自動", "Automatic")
	case windows.SERVICE_BOOT_START:
		return t("ブート", "Boot")
	case windows.SERVICE_DEMAND_START:
		return t("手動", "Manual")
	case windows.SERVICE_DISABLED:
		return t("無効", "Disabled")
	case windows.SERVICE_SYSTEM_START:
		return t("システム", "System")
	default:
		return fmt.Sprintf(t("不明(%d)", "Unknown(%d)"), startType)
	}
}

func addAdminHint(err error) error {
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) || strings.Contains(err.Error(), "Access is denied") || strings.Contains(err.Error(), "アクセスが拒否") {
		return fmt.Errorf(t("%w\n管理者として実行してください", "%w\nRun this program as Administrator"), err)
	}
	return err
}
