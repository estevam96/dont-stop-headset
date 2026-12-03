$ErrorActionPreference = "Stop"

$RootDir = Resolve-Path (Join-Path $PSScriptRoot "..\..")
$DistDir = Join-Path $RootDir "dist"
New-Item -ItemType Directory -Force -Path $DistDir | Out-Null

$Version = if ([string]::IsNullOrWhiteSpace($env:VERSION)) { "dev" } else { $env:VERSION.Trim() }
$WinVersion = "0.0.0.0"
if ($Version -match '^v?(\d+\.\d+\.\d+)') {
    $WinVersion = "$($Matches[1]).0"
}

Push-Location $RootDir
try {
    if (-not (Test-Path "internal\assets\app_icon_256.png")) {
        Write-Host "==> Generating icons..."
        go run ./cmd/genicons
        if ($LASTEXITCODE -ne 0) {
            throw "genicons failed with exit code $LASTEXITCODE"
        }
    }

    Write-Host "==> Embedding Windows icon & version metadata (go-winres)..."
    go run github.com/tc-hib/go-winres@v0.3.3 make `
        --in "packaging\windows\winres\winres.json" `
        --out "cmd\dont-stop-headset\rsrc" `
        --arch amd64 `
        --product-version $WinVersion `
        --file-version $WinVersion
    if ($LASTEXITCODE -ne 0) {
        throw "go-winres failed with exit code $LASTEXITCODE"
    }

    Write-Host "==> Building Windows GUI executable (CGO_ENABLED=1)..."
    $env:CGO_ENABLED = "1"
    $OutExe = Join-Path $DistDir "DontStopHeadset.exe"
    $LdFlags = "-s -w -H=windowsgui -X dont-stop-headset/internal/version.Version=$Version"
    go build -ldflags="$LdFlags" -o $OutExe ./cmd/dont-stop-headset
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
        if ($Version -ne "dev") {
            $IsccArgs += "/DMyAppVersion=$Version"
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
    Remove-Item -Path (Join-Path $RootDir "cmd\dont-stop-headset\rsrc_windows_*.syso") -Force -ErrorAction SilentlyContinue
    Pop-Location
}
