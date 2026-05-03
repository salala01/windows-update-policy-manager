package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy = 0x0002
	wmSize    = 0x0005
	wmCommand = 0x0111
	wmSetFont = 0x0030

	wsOverlappedWindow = 0x00cf0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsTabstop          = 0x00010000
	wsVScroll          = 0x00200000

	wsExClientEdge = 0x00000200

	bsPushButton = 0x00000000
	bsGroupBox   = 0x00000007

	esMultiline   = 0x0004
	esAutovscroll = 0x0040
	esReadonly    = 0x0800
	esWantReturn  = 0x1000

	cwUseDefault = 0x80000000

	colorBtnFace = 15

	defaultGUIFont = 17

	mbOK              = 0x00000000
	mbIconError       = 0x00000010
	mbIconInformation = 0x00000040

	swShownormal = 1

	idcArrow       = 32512
	idiApplication = 32512
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	procRegisterClassEx = user32.NewProc("RegisterClassExW")
	procCreateWindowEx  = user32.NewProc("CreateWindowExW")
	procDefWindowProc   = user32.NewProc("DefWindowProcW")
	procShowWindow      = user32.NewProc("ShowWindow")
	procUpdateWindow    = user32.NewProc("UpdateWindow")
	procGetMessage      = user32.NewProc("GetMessageW")
	procTranslateMsg    = user32.NewProc("TranslateMessage")
	procDispatchMsg     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage = user32.NewProc("PostQuitMessage")
	procSendMessage     = user32.NewProc("SendMessageW")
	procSetWindowText   = user32.NewProc("SetWindowTextW")
	procMessageBox      = user32.NewProc("MessageBoxW")
	procMoveWindow      = user32.NewProc("MoveWindow")
	procEnableWindow    = user32.NewProc("EnableWindow")
	procLoadCursor      = user32.NewProc("LoadCursorW")
	procLoadIcon        = user32.NewProc("LoadIconW")

	procGetStockObject           = gdi32.NewProc("GetStockObject")
	procGetModuleHandle          = kernel32.NewProc("GetModuleHandleW")
	procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")
	procShellExecute             = shell32.NewProc("ShellExecuteW")
	windowProcCallback           = syscall.NewCallback(windowProc)
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct {
	x int32
	y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

func createWindow(exStyle uintptr, className *uint16, title *uint16, style uintptr, x, y, width, height int, parent, id uintptr) uintptr {
	hwnd, _, _ := procCreateWindowEx.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		style,
		uintptr(x),
		uintptr(y),
		uintptr(width),
		uintptr(height),
		parent,
		id,
		app.hInstance,
		0,
	)
	return hwnd
}

func moveWindow(hwnd uintptr, x, y, width, height int) {
	if hwnd == 0 {
		return
	}
	procMoveWindow.Call(hwnd, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 1)
}

func getModuleHandle() (uintptr, error) {
	hInstance, _, callErr := procGetModuleHandle.Call(0)
	if hInstance == 0 {
		return 0, win32Error("GetModuleHandleW", callErr)
	}
	return hInstance, nil
}

func getUserDefaultUILanguage() uint16 {
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	return uint16(langID)
}

func setWindowText(hwnd uintptr, text string) {
	if hwnd == 0 {
		return
	}
	procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(mustUTF16Ptr(text))))
}

func enableWindow(hwnd uintptr, enabled bool) {
	if hwnd == 0 {
		return
	}
	value := uintptr(0)
	if enabled {
		value = 1
	}
	procEnableWindow.Call(hwnd, value)
}

func showMessage(owner uintptr, title, text string, flags uintptr) {
	procMessageBox.Call(owner, uintptr(unsafe.Pointer(mustUTF16Ptr(text))), uintptr(unsafe.Pointer(mustUTF16Ptr(title))), flags)
}

func isElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func relaunchAsAdmin() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	workingDir, err := os.Getwd()
	if err != nil {
		return err
	}

	ret, _, callErr := procShellExecute.Call(
		app.hwnd,
		uintptr(unsafe.Pointer(mustUTF16Ptr("runas"))),
		uintptr(unsafe.Pointer(mustUTF16Ptr(exePath))),
		0,
		uintptr(unsafe.Pointer(mustUTF16Ptr(workingDir))),
		swShownormal,
	)
	if ret <= 32 {
		return win32Error("ShellExecuteW(runas)", callErr)
	}

	os.Exit(0)
	return nil
}

func mustUTF16Ptr(value string) *uint16 {
	ptr, err := windows.UTF16PtrFromString(value)
	if err != nil {
		panic(err)
	}
	return ptr
}

func win32Error(operation string, err error) error {
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return fmt.Errorf("%s failed", operation)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
