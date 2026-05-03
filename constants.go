package main

const (
	appTitle        = "WindowsUpdateDisabler"
	appIconID       = 1
	windowClassName = "WindowsUpdateDisablerWindow"
	auPolicyPath    = `SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`
	ntVersionPath   = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`

	valueNoAutoUpdate                    = "NoAutoUpdate"
	valueAUOptions                       = "AUOptions"
	valueNoAutoRebootWithLoggedOnUsers   = "NoAutoRebootWithLoggedOnUsers"
	valueAlwaysAutoRebootAtScheduledTime = "AlwaysAutoRebootAtScheduledTime"
)

const (
	idDisableUpdates = 1001
	idNotifyOnly     = 1002
	idDisableReboot  = 1003
	idClearPolicies  = 1004
	idRefresh        = 1005
	idRunAsAdmin     = 1006
)
