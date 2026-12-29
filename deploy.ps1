# Copies build\inkwhisky to the tablet's AppLoad folder over SSH; uploads a
# settings file only when -SettingsFile names one. Close InkWhisky on
# the tablet first. The steps are the shared module's deploy-app.ps1.
param(
    [Parameter(Mandatory)][string]$Tablet,
    [string]$SettingsFile
)
& (Join-Path (& (Join-Path $PSScriptRoot 'common.ps1')) 'deploy-app.ps1') -Root $PSScriptRoot -Name 'inkwhisky' -ConfigName 'inkwhisky' -Tablet $Tablet -SettingsFile $SettingsFile
