param([Parameter(Mandatory)][string]$Tag)
$ErrorActionPreference = "Stop"
$vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
$vs = & $vswhere -latest -products * -property installationPath
if (-not $vs) { throw "MSVC installation missing" }
$arch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq 'Arm64') { 'arm64' } else { 'amd64' }
$component = if ($arch -eq 'arm64') { 'Microsoft.VisualStudio.Component.VC.Runtimes.ARM64.Spectre' } else { 'Microsoft.VisualStudio.Component.VC.Runtimes.x86.x64.Spectre' }
if (-not (& $vswhere -latest -products * -requires $component -property installationPath)) {
    $setup = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\setup.exe"
    $p = Start-Process -FilePath $setup -ArgumentList "modify --installPath `"$vs`" --add $component --passive --norestart" -Wait -PassThru
    if ($p.ExitCode -notin 0,3010) { throw "Visual Studio component install failed: $($p.ExitCode)" }
}
Import-Module (Join-Path $vs 'Common7\Tools\Microsoft.VisualStudio.DevShell.dll')
Enter-VsDevShell -VsInstallPath $vs -SkipAutomaticLocation -DevCmdArguments "-arch=$arch -host_arch=$arch"
python ci/build.py --tag $Tag
exit $LASTEXITCODE
