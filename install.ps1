$ErrorActionPreference = "Stop"

$Repo = "iamkorun/gitclean"
$Binary = "gitclean"

# Detect architecture
$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default {
        Write-Error "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE"
        exit 1
    }
}

# Fetch latest release tag
Write-Host "Fetching latest release..." -ForegroundColor Cyan
$Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Version = $Tag.TrimStart("v")

if (-not $Tag) {
    Write-Error "Could not determine latest release tag"
    exit 1
}

# Build download URL
$Archive = "${Binary}_${Version}_windows_${Arch}.zip"
$Url = "https://github.com/$Repo/releases/download/$Tag/$Archive"

Write-Host "Downloading $Binary $Tag for windows/$Arch..." -ForegroundColor Cyan
$TmpDir = Join-Path $env:TEMP "gitclean-install"
if (Test-Path $TmpDir) { Remove-Item -Recurse -Force $TmpDir }
New-Item -ItemType Directory -Path $TmpDir | Out-Null

$ZipPath = Join-Path $TmpDir $Archive
Invoke-WebRequest -Uri $Url -OutFile $ZipPath -UseBasicParsing

# Extract
Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force

# Install to LOCALAPPDATA\gitclean
$InstallDir = Join-Path $env:LOCALAPPDATA "gitclean"
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir | Out-Null
}

Copy-Item -Path (Join-Path $TmpDir "${Binary}.exe") -Destination (Join-Path $InstallDir "${Binary}.exe") -Force

# Add to user PATH if not present
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path = "$env:Path;$InstallDir"
    Write-Host "Added $InstallDir to user PATH" -ForegroundColor Yellow
}

# Cleanup
Remove-Item -Recurse -Force $TmpDir

Write-Host ""
Write-Host "gitclean $Tag installed to $InstallDir\${Binary}.exe" -ForegroundColor Green
Write-Host "Restart your terminal, then run 'gitclean' in any git repository." -ForegroundColor Cyan
