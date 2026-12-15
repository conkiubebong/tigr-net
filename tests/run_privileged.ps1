# Runs the privileged tests of tigr_net (raw sockets, SO_BINDTODEVICE, multicast, ICMP sockets)
# inside two Linux network namespaces in WSL Debian, as root. Nothing leaves the machine.
#   powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_privileged.ps1 [-Daomai PATH] [-Distro Debian]
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$Distro = 'Debian')
$ErrorActionPreference = 'Continue'
$root = Split-Path -Parent $PSScriptRoot
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('tigr-net-priv-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $tmp | Out-Null
Set-Location $root
function ToWsl([string]$p) { '/mnt/' + $p.Substring(0, 1).ToLower() + $p.Substring(2).Replace('\', '/') }
& $Daomai build tests/test_privileged.tg --target=linux --path "$root\tests\select_linux" --path $root -o "$tmp\tp_linux"
if ($LASTEXITCODE -ne 0) { exit 1 }
$bin = ToWsl "$tmp\tp_linux"
$setup = 'ip netns del tn-test 2>/dev/null; ip netns del tn-peer 2>/dev/null; ip netns add tn-test && ip netns add tn-peer && ip netns exec tn-test sysctl -qw net.ipv6.conf.default.accept_dad=0 && ip link add veth-a type veth peer name veth-b && ip link set veth-a netns tn-test && ip link set veth-b netns tn-peer' +
  ' && ip -n tn-test link set lo up multicast on && ip -n tn-test link set veth-a address 02:00:00:00:77:01 mtu 1400 up && ip -n tn-test addr add 10.77.0.1/24 dev veth-a' +
  ' && ip netns exec tn-test sysctl -qw net.ipv4.ping_group_range=\"0 2147483647\" && ip -n tn-peer link set lo up && ip -n tn-peer link set veth-b up && ip -n tn-peer addr add 10.77.0.2/24 dev veth-b'
wsl -d $Distro -u root -- bash -c "$setup"
if ($LASTEXITCODE -ne 0) { Write-Host 'namespace setup failed'; exit 1 }
wsl -d $Distro -u root -- bash -c "timeout 120 ip netns exec tn-test $bin"
$rc = $LASTEXITCODE
# interface listing against Go net.Interfaces() in a namespace with a veth pair, several addresses, a /32 on lo
if (Get-Command go -ErrorAction SilentlyContinue) {
    $env:GOOS = 'linux'; $env:GOARCH = 'amd64'
    Push-Location "$root\tests\golden"; go build -o "$tmp\ifaces_go" ifaces.go; Pop-Location
    Remove-Item Env:GOOS; Remove-Item Env:GOARCH
    & $Daomai build tests/ifaces_dump.tg --target=linux --path "$root\tests\select_linux" --path $root -o "$tmp\ifaces_tg"
    $gsetup = 'ip netns del tn-t2 2>/dev/null; ip netns add tn-t2 && ip -n tn-t2 link set lo up && ip link add tnva type veth peer name tnvb && ip link set tnva netns tn-t2 && ip link set tnvb up && ip -n tn-t2 link set tnva address 02:aa:bb:cc:00:01 mtu 1280 up && ip -n tn-t2 addr add 10.5.5.5/16 dev tnva && ip -n tn-t2 addr add 10.5.6.6/30 dev tnva && ip -n tn-t2 -6 addr add fd00::5/64 dev tnva nodad && ip -n tn-t2 addr add 192.0.2.9/32 dev lo'
    wsl -d $Distro -u root -- bash -c $gsetup
    $g = ToWsl "$tmp\ifaces_go"; $q = ToWsl "$tmp\ifaces_tg"
    wsl -d $Distro -u root -- bash -c "ip netns exec tn-t2 $g > /tmp/tn-go.txt; ip netns exec tn-t2 $q > /tmp/tn-tg.txt; diff /tmp/tn-go.txt /tmp/tn-tg.txt"
    if ($LASTEXITCODE -ne 0) { Write-Host 'INTERFACE LISTING DIFFERS FROM GO'; $rc = 1 } else { Write-Host 'interface listing equals Go net.Interfaces()' }
    wsl -d $Distro -u root -- bash -c "ip netns del tn-t2; ip link del tnvb 2>/dev/null; true"
} else { Write-Host 'go not found: interface golden skipped' }
wsl -d $Distro -u root -- bash -c "ip netns del tn-test; ip netns del tn-peer"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
if ($rc -ne 0) { Write-Host 'PRIVILEGED TESTS FAILED'; exit 1 }
Write-Host 'PRIVILEGED TESTS PASSED'
