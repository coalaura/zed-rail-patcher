param(
    [Parameter(Mandatory)][string]$Tag,
    [ValidateSet('amd64', 'arm64')][string]$Architecture,
    [string[]]$BuildArguments = @()
)
$ErrorActionPreference = "Stop"
$vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
$hostArch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq 'Arm64') { 'arm64' } else { 'amd64' }
if (-not $Architecture) { $Architecture = $hostArch }

$vs = & $vswhere -latest -products * -property installationPath
if (-not $vs) { throw "MSVC installation missing" }
if ($BuildArguments -notcontains '--editor-in') {
    $vcArch = if ($Architecture -eq 'arm64') { 'ARM64' } else { 'x86.x64' }
    $components = @("Microsoft.VisualStudio.Component.VC.Tools.$vcArch", "Microsoft.VisualStudio.Component.VC.Runtimes.$vcArch.Spectre")
    $ready = & $vswhere -latest -products * -requires $components -property installationPath
    if ($ready) {
        $vs = $ready
    } else {
        $setup = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\setup.exe"
        $add = ($components | ForEach-Object { "--add $_" }) -join ' '
        $p = Start-Process -FilePath $setup -ArgumentList "modify --installPath `"$vs`" $add --passive --norestart" -Wait -PassThru
        if ($p.ExitCode -notin 0,3010) { throw "Visual Studio component install failed: $($p.ExitCode)" }
    }
}
Import-Module (Join-Path $vs 'Common7\Tools\Microsoft.VisualStudio.DevShell.dll')
Enter-VsDevShell -VsInstallPath $vs -SkipAutomaticLocation -DevCmdArguments "-arch=$Architecture -host_arch=$hostArch"
python ci/build.py --tag $Tag @BuildArguments
exit $LASTEXITCODE
