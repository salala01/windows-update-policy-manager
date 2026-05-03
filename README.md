# 🛡️ WindowsUpdatePolicyManager

WindowsUpdatePolicyManager is a lightweight Windows utility for controlling local Windows Update policies on Windows Server and Windows 11.

It provides a GUI-first workflow for toggling automatic updates, notify-only mode, and automatic restart behavior without disabling or breaking the Windows Update service itself.

## 📌 Overview

This tool changes local computer policy registry values under:

```text
HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU
```

It is intended for administrators who want quick control over Windows Update policy behavior on a local machine.

## ✨ Features

- Toggle automatic Windows Update on or off
- Toggle notify-only update mode on or off
- Toggle automatic restart after updates on or off
- View current OS, privilege, Windows Update service, and local policy status
- Relaunch as Administrator from the GUI
- Clear only the local policy values managed by this tool
- Supports English and Japanese UI text based on the Windows UI language
- Embeds the application icon into the executable
- Builds as a GUI application without a console window

## ✅ Requirements

- Windows Server or Windows 11
- Administrator privileges to change policies
- Go 1.25 or later to build from source
- PowerShell to run the included build script

## 🚀 Quick Start

Build the app:

```powershell
powershell -ExecutionPolicy Bypass -File build.ps1
```

Run the generated executable:

```text
WindowsUpdatePolicyManager.exe
```

If policy-changing buttons are disabled, use `Restart as Administrator` in the GUI.

## 🖥️ GUI Usage

Run `WindowsUpdatePolicyManager.exe` without arguments to open the GUI.

The main buttons automatically change their labels based on the current policy state.

| Button | Behavior |
| --- | --- |
| `Enable/Disable Automatic Updates` | Toggles `NoAutoUpdate` between enabled and disabled update behavior |
| `Enable/Disable Notify Only` | Toggles notify-before-download mode |
| `Enable/Disable Automatic Restart` | Toggles automatic restart suppression after updates |
| `Clear Policies` | Removes the policy values managed by this tool |
| `Refresh Status` | Reloads the displayed status from the registry and service manager |
| `Restart as Administrator` | Relaunches the app through UAC with administrator privileges |

The status panel shows:

- Detected Windows version
- Current privilege level
- Windows Update service state and start type
- Current local Windows Update policy values
- Summary for automatic updates, notify-only mode, and automatic restart
- Last operation result

## ⌨️ CLI Usage

The application includes command-line commands. The default `build.ps1` output is a GUI-subsystem executable, so it does not open a console window. For visible terminal output, build a console variant:

```powershell
go generate ./...
go build -o "WindowsUpdatePolicyManager-cli.exe" .
```

Usage:

```text
WindowsUpdatePolicyManager-cli.exe [status|disable|enable|notify|disable-notify|disable-reboot|enable-reboot|undo]
```

| Command | Aliases | Effect |
| --- | --- | --- |
| `status` | none | Shows current Windows Update policy status |
| `disable` | `apply`, `disable-updates` | Disables automatic updates |
| `enable` | `enable-updates` | Enables automatic updates and clears notify-only mode |
| `notify` | `notify-only` | Enables notify-only mode |
| `disable-notify` | `notify-off` | Disables notify-only mode |
| `disable-reboot` | none | Disables automatic restart after updates |
| `enable-reboot` | none | Enables automatic restart after updates |
| `undo` | `remove`, `restore` | Removes the local policy values handled by this tool |
| `help` | `-h`, `--help`, `/?` | Shows command help |

## 🔧 Policy Mapping

All policy changes are written to `HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`.

| Action | Registry changes |
| --- | --- |
| Disable automatic updates | Sets `NoAutoUpdate=1`, deletes `AUOptions` |
| Enable automatic updates | Sets `NoAutoUpdate=0`, deletes `AUOptions` |
| Enable notify-only mode | Sets `NoAutoUpdate=0`, sets `AUOptions=2` |
| Disable notify-only mode | Sets `NoAutoUpdate=0`, deletes `AUOptions` |
| Disable automatic restart | Sets `NoAutoRebootWithLoggedOnUsers=1`, sets `AlwaysAutoRebootAtScheduledTime=0` |
| Enable automatic restart | Sets `NoAutoRebootWithLoggedOnUsers=0`, deletes `AlwaysAutoRebootAtScheduledTime` |
| Clear policies | Deletes `NoAutoUpdate`, `AUOptions`, `NoAutoRebootWithLoggedOnUsers`, and `AlwaysAutoRebootAtScheduledTime` |

## 🏗️ Build From Source

Use the included build script for the normal GUI build:

```powershell
powershell -ExecutionPolicy Bypass -File build.ps1
```

The script runs:

```powershell
go generate ./...
go build -ldflags "-H=windowsgui" -o "WindowsUpdatePolicyManager.exe" .
```

The `-H=windowsgui` linker flag prevents the terminal-like console window from opening with the GUI.

Optional console build for CLI output:

```powershell
go generate ./...
go build -o "WindowsUpdatePolicyManager-cli.exe" .
```

## 🎨 Icon And Resources

The app icon is stored at:

```text
assets/icon.ico
```

The Windows resource object is generated as:

```text
resource_windows_amd64.syso
```

Regenerate the resource object with:

```powershell
go generate ./...
```

If you want to regenerate the icon file itself, run:

```powershell
go run ./tools/make_icon.go
go generate ./...
```

## 🧪 Development Checks

Run tests:

```powershell
go test ./...
```

Format Go files:

```powershell
gofmt -w *.go tools\*.go
```

Build the release-style GUI executable:

```powershell
powershell -ExecutionPolicy Bypass -File build.ps1
```

## 📁 Project Layout

| Path | Purpose |
| --- | --- |
| `main.go` | Entry point that dispatches CLI commands or opens the GUI |
| `gui.go` | Win32 GUI window, controls, layout, and button handling |
| `policy.go` | Registry policy operations and status text generation |
| `win32.go` | Win32 API wrappers and constants |
| `i18n.go` | English/Japanese UI language selection |
| `cli.go` | Command-line command handling |
| `constants.go` | App constants, policy value names, and control IDs |
| `assets/icon.ico` | Application icon |
| `resource_generate.go` | `go generate` hook for the Windows resource object |
| `resource_windows_amd64.syso` | Generated Windows resource object linked into the executable |
| `tools/make_icon.go` | Icon generator |
| `tools/make_resource.go` | ICO-to-COFF resource generator |
| `build.ps1` | GUI build script |

## ⚠️ Important Notes

- This tool modifies local machine policy values only.
- Administrator privileges are required to change policies under `HKLM`.
- Domain Group Policy or MDM settings may override local policy values.
- The Windows Update service itself is not disabled by this tool.
- Policy changes may not apply instantly in every environment.
- After changing policies, you may need to run `gpupdate /target:computer /force` or restart the Windows Update service.

Apply policies immediately with:

```powershell
gpupdate /target:computer /force
```

## 🧯 Troubleshooting

| Problem | Fix |
| --- | --- |
| A console window opens with the GUI | Build with `build.ps1` or use `go build -ldflags "-H=windowsgui"` |
| Policy buttons are disabled | Relaunch with `Restart as Administrator` |
| Changes fail with access denied | Run the app as Administrator |
| Settings revert later | Check domain Group Policy or MDM management |
| Icon does not update after rebuilding | Run `go generate ./...`, rebuild, and refresh Windows Explorer icon cache if needed |
| CLI output is not visible | Build the optional console variant without `-H=windowsgui` |

## 🧹 Restore Defaults

Use `Clear Policies` in the GUI or run:

```powershell
WindowsUpdatePolicyManager-cli.exe undo
```

This removes only the policy values managed by this tool.

## 📄 License

No license file is currently included. Add a license before redistributing the project publicly.
