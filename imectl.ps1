$ErrorActionPreference = 'Stop'
$session = $env:PSMUX_TARGET_SESSION
if (-not $session) {
	throw 'run this script from psmux'
}
try {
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
	$focus = "if-shell -F '#{@imectl_nvim}' 'send-keys -H 1b 5b 49'"
	$hooks = psmux show-hooks -t $session | Out-String
	foreach ($hook in 'pane-focus-in', 'after-select-window', 'client-session-changed') {
		if ($hooks -notmatch "(?m)^$hook\b.*@imectl_nvim") {
			psmux set-hook -t $session -ga $hook $focus
		}
	}
} catch {
	psmux display-message -t $session "imectl: $_"
}
