$ErrorActionPreference = 'Stop'
$session = $env:PSMUX_TARGET_SESSION
try {
	if (-not $session) {
		throw 'run this script from psmux'
	}
	$bin = & (Join-Path $PSScriptRoot 'scripts/install.ps1')
	& $bin watch --help | Out-Null
	if ($LASTEXITCODE -ne 0) {
		throw "$bin does not support watch"
	}
	$socket = (psmux display-message -t $session -p '#{socket_path}' | Out-String).Trim()
	if (-not $socket) {
		throw "no psmux session: $session"
	}
	$arguments = @('watch')
	$namespace = Split-Path -Leaf $socket
	if ($namespace -ne 'default') {
		$arguments += '-L', $namespace
	}
	Start-Process -WindowStyle Hidden -WorkingDirectory $HOME -FilePath $bin -ArgumentList $arguments
} catch {
	psmux display-message -t $session "imectl: $_"
}
