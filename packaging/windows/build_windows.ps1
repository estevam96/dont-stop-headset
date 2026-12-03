$ErrorActionPreference = "Stop"

$RootDir = Resolve-Path (Join-Path $PSScriptRoot "..\..")
$DistDir = Join-Path $RootDir "dist"
New-Item -ItemType Directory -Force -Path $DistDir | Out-Null

Push-Location $RootDir
try {
    if (-not (Test-Path "internal\assets\app_icon_512.png")) {
        Write-Host "==> Generating icons..."
        go run ./cmd/genicons
    }

    Write-Host "==> Building Windows GUI executable (CGO_ENABLED=1)..."
    $env:CGO_ENABLED = "1"
    $OutExe = Join-Path $DistDir "DontStopHeadset.exe"
    go build -ldflags="-s -w -H=windowsgui" -o $OutExe ./cmd/dont-stop-headset
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
    Write-Host "Built: $OutExe"

    $IsccPaths = @(
        "iscc.exe",
        "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
        "${env:ProgramFiles}\Inno Setup 6\ISCC.exe"
    )
    $Iscc = $null
    foreach ($Candidate in $IsccPaths) {
        if (Get-Command $Candidate -ErrorAction SilentlyContinue) {
            $Iscc = (Get-Command $Candidate).Source
            break
        }
        if (Test-Path $Candidate) {
            $Iscc = $Candidate
            break
        }
    }

    if ($null -ne $Iscc) {
        Write-Host "==> Building Inno Setup installer..."
        $IsccArgs = @()
        if (-not [string]::IsNullOrWhiteSpace($env:VERSION)) {
            $IsccArgs += "/DMyAppVersion=$($env:VERSION)"
        }
        $IsccArgs += (Join-Path $PSScriptRoot "installer.iss")
        & $Iscc @IsccArgs
        if ($LASTEXITCODE -ne 0) {
            throw "ISCC failed with exit code $LASTEXITCODE"
        }
    } else {
        Write-Warning "Inno Setup (ISCC.exe) not found. Portable executable created at $OutExe."
    }
} finally {
    Pop-Location
}
