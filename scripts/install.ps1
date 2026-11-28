$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

if ($env:IMECTL_BIN) {
	Write-Output $env:IMECTL_BIN
	exit 0
}

$root = Split-Path -Parent $PSScriptRoot
$version = if ($env:IMECTL_VERSION) { $env:IMECTL_VERSION } else { 'v' + (Get-Content (Join-Path $root 'version.txt') -Raw).Trim() }
$dataHome = if ($env:XDG_DATA_HOME) { $env:XDG_DATA_HOME } else { Join-Path $HOME '.local/share' }
$data = Join-Path $dataHome 'imectl'
$bin = Join-Path $data "$version/imectl.exe"

if (-not (Test-Path $bin)) {
	$tmp = Join-Path $data ('download.' + [guid]::NewGuid())
	try {
		$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
		$asset = "imectl-windows-$arch.exe"
		$url = "https://github.com/ToshihiroOgino/imectl/releases/download/$version"
		New-Item -ItemType Directory -Force $tmp | Out-Null
		foreach ($file in $asset, 'checksums.txt') {
			Invoke-WebRequest -UseBasicParsing -TimeoutSec 60 -Uri "$url/$file" -OutFile (Join-Path $tmp $file)
		}
		$line = Get-Content (Join-Path $tmp 'checksums.txt') | Where-Object { ($_ -split '\s+')[1] -eq $asset }
		$actual = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $asset)).Hash
		if (-not $line -or $actual -ne ($line -split '\s+')[0]) {
			throw "checksum mismatch: $asset"
		}
		New-Item -ItemType Directory -Force (Split-Path -Parent $bin) | Out-Null
		Move-Item -Force (Join-Path $tmp $asset) $bin
	} catch {
		$previous = Get-ChildItem (Join-Path $data 'v*/imectl.exe') -ErrorAction SilentlyContinue |
			Where-Object { $_.Directory.Name -match '^v\d+\.\d+\.\d+$' } |
			Sort-Object { [version]$_.Directory.Name.TrimStart('v') } |
			Select-Object -Last 1
		if (-not $previous) {
			throw
		}
		[Console]::Error.WriteLine("imectl: failed to download $version, using $($previous.FullName)")
		$bin = $previous.FullName
	} finally {
		Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
	}
}
Write-Output $bin
