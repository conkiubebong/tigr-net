# Regenerates tests/vectors/golden.tsv from Go's net/netip and net (needs Go on PATH).
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$out = & go run (Join-Path $root 'tests/golden/gen.go')
[IO.File]::WriteAllText((Join-Path $root 'tests/vectors/golden.tsv'), (($out -join "`n") + "`n"), (New-Object Text.UTF8Encoding $false))
