param(
    [Parameter(Mandatory = $true)][string]$Zip,
    [Parameter(Mandatory = $true)][string]$Version,
    [Parameter(Mandatory = $true)][string]$Sha256
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$target = Join-Path $root "internal/speech/binaries"
$work = Join-Path ([IO.Path]::GetTempPath()) ("morse-prism-" + [guid]::NewGuid())
$stage = Join-Path $work "stage"
$backup = Join-Path $work "backup"
New-Item -ItemType Directory -Path $stage | Out-Null
New-Item -ItemType Directory -Path $backup | Out-Null

try {
    $actual = (Get-FileHash -LiteralPath $Zip -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $Sha256.ToLowerInvariant()) {
        throw "Prism archive SHA256 mismatch: got $actual"
    }
    Expand-Archive -LiteralPath $Zip -DestinationPath $work
    $prism = Get-ChildItem $work -Recurse -Filter prism.dll |
        Where-Object { $_.DirectoryName -match 'release[\\/]bin$' } |
        Select-Object -First 1
    if (-not $prism) { throw "release prism.dll not found in $Zip" }
    $bin = $prism.DirectoryName
    $releaseRoot = Split-Path -Parent $bin
    $allowed = @("prism.dll", "SpeechCore.dll", "SRAL.dll", "tolk.dll", "UniversalSpeech.dll")
    $unexpected = Get-ChildItem $bin -Filter *.dll |
        Where-Object { $_.Name -notin $allowed }
    if ($unexpected) {
        throw "unexpected Prism DLLs: $($unexpected.Name -join ', ')"
    }
    foreach ($name in $allowed) {
        $source = Join-Path $bin $name
        if (-not (Test-Path -LiteralPath $source)) { throw "required Prism file missing: $name" }
        Copy-Item -LiteralPath $source -Destination (Join-Path $stage $name) -Force
    }
    $license = Get-ChildItem $releaseRoot -File -Filter "LICENSE*" | Select-Object -First 1
    if (-not $license) { throw "Prism release LICENSE not found next to $bin" }
    Copy-Item -LiteralPath $license.FullName -Destination (Join-Path $stage "LICENSE") -Force
    [IO.File]::WriteAllText((Join-Path $stage "VERSION"), $Version, (New-Object System.Text.UTF8Encoding($false)))
    $sums = [string[]]@(foreach ($name in $allowed) {
        $hash = (Get-FileHash -LiteralPath (Join-Path $stage $name) -Algorithm SHA256).Hash
        "$hash  $name"
    })
    [IO.File]::WriteAllText((Join-Path $stage "SHA256SUMS"), ([string]::Join([char]10, $sums) + [char]10), (New-Object System.Text.UTF8Encoding($false)))

    $managed = @($allowed) + @("VERSION", "SHA256SUMS", "LICENSE")
    $installed = $false
    try {
        $existing = Get-ChildItem $target -File | Where-Object { $_.Name -in $managed }
        foreach ($file in $existing) {
            Move-Item -LiteralPath $file.FullName -Destination (Join-Path $backup $file.Name) -Force
        }
        Copy-Item -Path (Join-Path $stage "*") -Destination $target -Force
        foreach ($name in $managed) {
            if (-not (Test-Path -LiteralPath (Join-Path $target $name))) {
                throw "installed Prism file missing: $name"
            }
        }
        $installed = $true
    } catch {
        foreach ($file in Get-ChildItem $target -File | Where-Object { $_.Name -in $managed }) {
            Remove-Item -LiteralPath $file.FullName -Force
        }
        foreach ($file in Get-ChildItem $backup -File) {
            Move-Item -LiteralPath $file.FullName -Destination (Join-Path $target $file.Name) -Force
        }
        throw
    }
    if (-not $installed) { throw "Prism installation did not complete" }
    Write-Output "Updated Prism to $Version in $target"
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
