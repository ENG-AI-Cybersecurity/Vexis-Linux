# Vexis Linux Daemon Installation Script (Windows)
# Run as Administrator

$ServiceName = "Vexis LinuxDaemon"
$BinaryPath = "$PSScriptRoot\..\cmd\Vexis Linuxd\Vexis Linuxd.exe"

# Check if running as admin
if (-NOT ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole] "Administrator")) {
    Write-Error "Please run this script as Administrator"
    exit 1
}

# Build the daemon first
Write-Host "Building Vexis Linuxd..."
Push-Location "$PSScriptRoot\.."
go build -o cmd/Vexis Linuxd/Vexis Linuxd.exe ./cmd/Vexis Linuxd
Pop-Location

# Register as Windows Service
Write-Host "Registering $ServiceName..."
New-Service -Name $ServiceName -BinaryPathName $BinaryPath -DisplayName "Vexis Linux Daemon" -StartupType Automatic -Description "Vexis Linux Lab Orchestration Daemon"

Write-Host "Starting service..."
Start-Service $ServiceName

Write-Host "Done! Service status:"
Get-Service $ServiceName
