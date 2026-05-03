$ErrorActionPreference = "Stop"

go generate ./...
go build -ldflags "-H=windowsgui" -o "WindowsUpdateDisabler.exe" .
