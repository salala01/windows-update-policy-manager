package main

import (
	"fmt"
	"os"
	"strings"
)

func runCommandLine(command string) bool {
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "apply", "disable", "disable-updates":
		return cliRun(disableAutomaticUpdatesPolicy)
	case "enable", "enable-updates":
		return cliRun(enableAutomaticUpdatesPolicy)
	case "notify", "notify-only":
		return cliRun(setNotifyOnlyPolicy)
	case "disable-notify", "notify-off":
		return cliRun(disableNotifyOnlyPolicy)
	case "disable-reboot":
		return cliRun(disableAutoRestartPolicy)
	case "enable-reboot":
		return cliRun(enableAutoRestartPolicy)
	case "undo", "remove", "restore":
		return cliRun(clearLocalPolicies)
	case "status":
		fmt.Print(buildStatusText())
		return true
	case "help", "-h", "--help", "/?":
		printUsage()
		return true
	default:
		return false
	}
}

func cliRun(action func() error) bool {
	if err := action(); err != nil {
		fmt.Fprintln(os.Stderr, t("エラー:", "Error:"), err)
		os.Exit(1)
	}
	return true
}

func printUsage() {
	fmt.Printf("Usage: %s.exe [status|disable|enable|notify|disable-notify|disable-reboot|enable-reboot|undo]\n", appTitle)
	fmt.Println()
	fmt.Println(t("引数なし: GUIを開きます", "No argument: open the GUI"))
	fmt.Println(t("  status          現在のWindows Updateポリシー状態を表示", "  status          Show current Windows Update policy status"))
	fmt.Println(t("  disable         自動更新を無効化", "  disable         Disable automatic updates"))
	fmt.Println(t("  enable          自動更新を有効化", "  enable          Enable automatic updates"))
	fmt.Println(t("  notify          通知のみを有効化", "  notify          Enable notify-only mode"))
	fmt.Println(t("  disable-notify  通知のみを無効化", "  disable-notify  Disable notify-only mode"))
	fmt.Println(t("  disable-reboot  更新後の自動再起動を無効化", "  disable-reboot  Disable automatic restart after updates"))
	fmt.Println(t("  enable-reboot   更新後の自動再起動を有効化", "  enable-reboot   Enable automatic restart after updates"))
	fmt.Println(t("  undo            このツールが扱うローカルポリシー値を削除", "  undo            Remove the local policy values handled by this tool"))
}
