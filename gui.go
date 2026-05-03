package main

import (
	"runtime"
	"unsafe"
)

var (
	app                  = &guiApp{}
	lastOperationMessage string
)

type guiApp struct {
	hInstance uintptr
	hwnd      uintptr
	font      uintptr

	grpAutomaticUpdates uintptr
	grpRestart          uintptr
	grpManagement       uintptr
	grpStatus           uintptr

	btnDisableUpdates uintptr
	btnNotifyOnly     uintptr
	btnDisableReboot  uintptr
	btnClearPolicies  uintptr
	btnRefresh        uintptr
	btnRunAsAdmin     uintptr
	statusEdit        uintptr
}

func runGUI() error {
	// Win32 windows and their message queues must stay on the creating OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInstance, err := getModuleHandle()
	if err != nil {
		return err
	}
	app.hInstance = hInstance

	if err := registerMainWindowClass(); err != nil {
		return err
	}

	className := mustUTF16Ptr(windowClassName)
	title := mustUTF16Ptr(appTitle)
	hwnd, _, callErr := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow|wsVisible,
		cwUseDefault,
		cwUseDefault,
		940,
		660,
		0,
		0,
		hInstance,
		0,
	)
	if hwnd == 0 {
		return win32Error("CreateWindowExW", callErr)
	}
	app.hwnd = hwnd

	createControls(hwnd)
	layoutControls(940, 660)
	refreshStatus()

	procShowWindow.Call(hwnd, swShownormal)
	procUpdateWindow.Call(hwnd)

	var message msg
	for {
		ret, _, callErr := procGetMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(ret) == -1 {
			return win32Error("GetMessageW", callErr)
		}
		if ret == 0 {
			break
		}
		procTranslateMsg.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&message)))
	}

	return nil
}

func registerMainWindowClass() error {
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	icon := loadAppIcon()
	className := mustUTF16Ptr(windowClassName)
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   windowProcCallback,
		hInstance:     app.hInstance,
		hIcon:         icon,
		hCursor:       cursor,
		hbrBackground: colorBtnFace + 1,
		lpszClassName: className,
		hIconSm:       icon,
	}

	atom, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return win32Error("RegisterClassExW", callErr)
	}
	return nil
}

func loadAppIcon() uintptr {
	icon, _, _ := procLoadIcon.Call(app.hInstance, appIconID)
	if icon != 0 {
		return icon
	}
	icon, _, _ = procLoadIcon.Call(0, idiApplication)
	return icon
}

func createControls(parent uintptr) {
	app.font, _, _ = procGetStockObject.Call(defaultGUIFont)

	app.grpAutomaticUpdates = createGroupBox(parent, t("自動更新", "Automatic Updates"))
	app.grpRestart = createGroupBox(parent, t("再起動", "Restart"))
	app.grpManagement = createGroupBox(parent, t("管理", "Management"))
	app.grpStatus = createGroupBox(parent, t("状態", "Status"))

	app.btnDisableUpdates = createButton(parent, idDisableUpdates, t("自動更新を切り替え", "Toggle Automatic Updates"))
	app.btnNotifyOnly = createButton(parent, idNotifyOnly, t("通知のみを切り替え", "Toggle Notify Only"))
	app.btnDisableReboot = createButton(parent, idDisableReboot, t("自動再起動を切り替え", "Toggle Automatic Restart"))
	app.btnClearPolicies = createButton(parent, idClearPolicies, t("ポリシー解除", "Clear Policies"))
	app.btnRefresh = createButton(parent, idRefresh, t("状態更新", "Refresh Status"))
	app.btnRunAsAdmin = createButton(parent, idRunAsAdmin, t("管理者として再起動", "Restart as Administrator"))

	app.statusEdit = createWindow(
		wsExClientEdge,
		mustUTF16Ptr("EDIT"),
		mustUTF16Ptr(""),
		wsChild|wsVisible|wsVScroll|esMultiline|esAutovscroll|esReadonly|esWantReturn,
		0,
		0,
		100,
		100,
		parent,
		0,
	)

	for _, hwnd := range []uintptr{
		app.grpAutomaticUpdates,
		app.grpRestart,
		app.grpManagement,
		app.grpStatus,
		app.btnDisableUpdates,
		app.btnNotifyOnly,
		app.btnDisableReboot,
		app.btnClearPolicies,
		app.btnRefresh,
		app.btnRunAsAdmin,
		app.statusEdit,
	} {
		if hwnd != 0 && app.font != 0 {
			procSendMessage.Call(hwnd, wmSetFont, app.font, 1)
		}
	}

	updateControlAvailability()
}

func createButton(parent uintptr, id int, label string) uintptr {
	return createWindow(
		0,
		mustUTF16Ptr("BUTTON"),
		mustUTF16Ptr(label),
		wsChild|wsVisible|wsTabstop|bsPushButton,
		0,
		0,
		100,
		28,
		parent,
		uintptr(id),
	)
}

func createGroupBox(parent uintptr, label string) uintptr {
	return createWindow(
		0,
		mustUTF16Ptr("BUTTON"),
		mustUTF16Ptr(label),
		wsChild|wsVisible|bsGroupBox,
		0,
		0,
		100,
		100,
		parent,
		0,
	)
}

func layoutControls(width, height int) {
	if app.statusEdit == 0 {
		return
	}
	if width < 760 {
		layoutStacked(width, height)
		return
	}
	layoutTwoColumn(width, height)
}

func layoutTwoColumn(width, height int) {
	padding := 16
	groupGap := 12
	leftWidth := 300
	buttonHeight := 32
	buttonXInset := 14
	buttonYInset := 28
	buttonGap := 8
	buttonWidth := leftWidth - buttonXInset*2

	autoY := padding
	autoH := 112
	restartY := autoY + autoH + groupGap
	restartH := 72
	managementY := restartY + restartH + groupGap
	managementH := 148
	statusX := padding + leftWidth + groupGap
	statusY := padding
	statusW := width - statusX - padding
	statusH := height - statusY - padding
	if statusW < 360 {
		statusW = 360
	}
	if statusH < 220 {
		statusH = 220
	}

	moveWindow(app.grpAutomaticUpdates, padding, autoY, leftWidth, autoH)
	moveWindow(app.btnDisableUpdates, padding+buttonXInset, autoY+buttonYInset, buttonWidth, buttonHeight)
	moveWindow(app.btnNotifyOnly, padding+buttonXInset, autoY+buttonYInset+buttonHeight+buttonGap, buttonWidth, buttonHeight)

	moveWindow(app.grpRestart, padding, restartY, leftWidth, restartH)
	moveWindow(app.btnDisableReboot, padding+buttonXInset, restartY+buttonYInset, buttonWidth, buttonHeight)

	moveWindow(app.grpManagement, padding, managementY, leftWidth, managementH)
	moveWindow(app.btnClearPolicies, padding+buttonXInset, managementY+buttonYInset, buttonWidth, buttonHeight)
	moveWindow(app.btnRefresh, padding+buttonXInset, managementY+buttonYInset+buttonHeight+buttonGap, buttonWidth, buttonHeight)
	moveWindow(app.btnRunAsAdmin, padding+buttonXInset, managementY+buttonYInset+(buttonHeight+buttonGap)*2, buttonWidth, buttonHeight)

	moveWindow(app.grpStatus, statusX, statusY, statusW, statusH)
	moveWindow(app.statusEdit, statusX+14, statusY+26, statusW-28, statusH-40)
}

func layoutStacked(width, height int) {
	padding := 14
	groupGap := 10
	buttonHeight := 32
	buttonXInset := 14
	buttonYInset := 28
	buttonGap := 8
	contentWidth := width - padding*2
	if contentWidth < 320 {
		contentWidth = 320
	}
	buttonWidth := contentWidth - buttonXInset*2

	y := padding
	autoH := 112
	restartH := 72
	managementH := 148

	moveWindow(app.grpAutomaticUpdates, padding, y, contentWidth, autoH)
	moveWindow(app.btnDisableUpdates, padding+buttonXInset, y+buttonYInset, buttonWidth, buttonHeight)
	moveWindow(app.btnNotifyOnly, padding+buttonXInset, y+buttonYInset+buttonHeight+buttonGap, buttonWidth, buttonHeight)
	y += autoH + groupGap

	moveWindow(app.grpRestart, padding, y, contentWidth, restartH)
	moveWindow(app.btnDisableReboot, padding+buttonXInset, y+buttonYInset, buttonWidth, buttonHeight)
	y += restartH + groupGap

	moveWindow(app.grpManagement, padding, y, contentWidth, managementH)
	moveWindow(app.btnClearPolicies, padding+buttonXInset, y+buttonYInset, buttonWidth, buttonHeight)
	moveWindow(app.btnRefresh, padding+buttonXInset, y+buttonYInset+buttonHeight+buttonGap, buttonWidth, buttonHeight)
	moveWindow(app.btnRunAsAdmin, padding+buttonXInset, y+buttonYInset+(buttonHeight+buttonGap)*2, buttonWidth, buttonHeight)
	y += managementH + groupGap

	statusH := height - y - padding
	if statusH < 180 {
		statusH = 180
	}
	moveWindow(app.grpStatus, padding, y, contentWidth, statusH)
	moveWindow(app.statusEdit, padding+14, y+26, contentWidth-28, statusH-40)
}

func windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCommand:
		handleCommand(int(wParam & 0xffff))
		return 0
	case wmSize:
		width := int(lParam & 0xffff)
		height := int((lParam >> 16) & 0xffff)
		layoutControls(width, height)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func handleCommand(id int) {
	switch id {
	case idDisableUpdates:
		if automaticUpdatesDisabled() {
			runGUIAction(t("自動更新を有効化しました。", "Automatic updates have been enabled."), enableAutomaticUpdatesPolicy)
		} else {
			runGUIAction(t("自動更新を無効化しました。", "Automatic updates have been disabled."), disableAutomaticUpdatesPolicy)
		}
	case idNotifyOnly:
		if notifyOnlyEnabled() {
			runGUIAction(t("通知のみを無効化しました。", "Notify-only mode has been disabled."), disableNotifyOnlyPolicy)
		} else {
			runGUIAction(t("通知のみを有効化しました。", "Notify-only mode has been enabled."), setNotifyOnlyPolicy)
		}
	case idDisableReboot:
		if autoRestartDisabled() {
			runGUIAction(t("更新後の自動再起動を有効化しました。", "Automatic restart after updates has been enabled."), enableAutoRestartPolicy)
		} else {
			runGUIAction(t("更新後の自動再起動を無効化しました。", "Automatic restart after updates has been disabled."), disableAutoRestartPolicy)
		}
	case idClearPolicies:
		runGUIAction(t("このツールが扱うローカルポリシー値を削除しました。", "The local policy values handled by this tool have been removed."), clearLocalPolicies)
	case idRefresh:
		lastOperationMessage = t("状態を更新しました。", "Status refreshed.")
		refreshStatus()
	case idRunAsAdmin:
		if err := relaunchAsAdmin(); err != nil {
			lastOperationMessage = t("管理者としての再起動に失敗しました: ", "Failed to restart as administrator: ") + err.Error()
			refreshStatus()
			showMessage(app.hwnd, t("エラー", "Error"), lastOperationMessage, mbOK|mbIconError)
		}
	}
}

func runGUIAction(successMessage string, action func() error) {
	if err := action(); err != nil {
		lastOperationMessage = t("エラー: ", "Error: ") + err.Error()
		refreshStatus()
		showMessage(app.hwnd, t("エラー", "Error"), lastOperationMessage, mbOK|mbIconError)
		return
	}

	lastOperationMessage = successMessage + t(
		"\r\n必要に応じて gpupdate /target:computer /force を実行するか、Windows Update サービスを再起動してください。",
		"\r\nRun 'gpupdate /target:computer /force' or restart the Windows Update service if you need the setting applied immediately.",
	)
	refreshStatus()
	showMessage(app.hwnd, t("完了", "Completed"), successMessage, mbOK|mbIconInformation)
}

func refreshStatus() {
	updateControlAvailability()
	setWindowText(app.statusEdit, buildStatusText())
}

func updateControlAvailability() {
	admin := isElevated()
	if automaticUpdatesDisabled() {
		setWindowText(app.btnDisableUpdates, t("自動更新を有効化", "Enable Automatic Updates"))
	} else {
		setWindowText(app.btnDisableUpdates, t("自動更新を無効化", "Disable Automatic Updates"))
	}
	if notifyOnlyEnabled() {
		setWindowText(app.btnNotifyOnly, t("通知のみを無効化", "Disable Notify Only"))
	} else {
		setWindowText(app.btnNotifyOnly, t("通知のみを有効化", "Enable Notify Only"))
	}
	if autoRestartDisabled() {
		setWindowText(app.btnDisableReboot, t("自動再起動を有効化", "Enable Automatic Restart"))
	} else {
		setWindowText(app.btnDisableReboot, t("自動再起動を無効化", "Disable Automatic Restart"))
	}

	enableWindow(app.btnDisableUpdates, admin)
	enableWindow(app.btnNotifyOnly, admin)
	enableWindow(app.btnDisableReboot, admin)
	enableWindow(app.btnClearPolicies, admin)
	enableWindow(app.btnRunAsAdmin, !admin)
}
