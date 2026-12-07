param(
    [Parameter(Mandatory = $true)][string]$Zip,
    [Parameter(Mandatory = $true)][string]$Version,
    [Parameter(Mandatory = $true)][string]$Sha256
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$target = Join-Path $root "internal/speech/binaries"
$work = Join-Path ([IO.Path]::GetTempPath()) ("morse-prism-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null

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
    $allowed = @("prism.dll", "SpeechCore.dll", "SRAL.dll", "tolk.dll", "UniversalSpeech.dll")
    foreach ($name in $allowed) {
        $source = Join-Path $bin $name
        if (-not (Test-Path -LiteralPath $source)) { throw "required Prism file missing: $name" }
        Copy-Item -LiteralPath $source -Destination (Join-Path $target $name) -Force
    }
    Set-Content (Join-Path $target "VERSION") $Version -NoNewline
    $unexpected = Get-ChildItem $target -Filter *.dll |
        Where-Object { $_.Name -notin $allowed }
    if ($unexpected) {
        throw "unexpected DLLs in $target: $($unexpected.Name -join ', ')"
    }
    $allowed | ForEach-Object { Get-FileHash -LiteralPath (Join-Path $target $_) -Algorithm SHA256 } |
        ForEach-Object { "$($_.Hash)  $([IO.Path]::GetFileName($_.Path))" } |
        Set-Content (Join-Path $target "SHA256SUMS")
    $license = Get-ChildItem $work -Recurse -Filter LICENSE |
        Where-Object { $_.DirectoryName -match 'prism' } |
        Select-Object -First 1
    if ($license) { Copy-Item $license.FullName (Join-Path $target "LICENSE") -Force }
    Write-Output "Updated Prism to $Version in $target"
} finally {
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
