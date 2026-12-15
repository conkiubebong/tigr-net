# Platforms

| Target | State |
|---|---|
| Windows x64 | tested, native build |
| Linux x64 | tested, native build (run in WSL Debian) |
| macOS (x64, arm64) | not implemented, untested: the `sockaddr` layout and constants differ |
| Android | not implemented. With DaoMai 0.2.4 the arm64 back end rejected raw memory access and list buffers in `@extern` calls, which this module needs |

## Choosing the operating system layer

The Tigr compiler cannot choose code by target, and a Windows build cannot load `libc.so.6` while a Linux build rejects Winsock calls. The socket logic is written once over a small system layer, and your program selects it with the file `tigr_net_sys.tg`.

- **Windows (default):** nothing to do. The installed `tigr_net_sys.tg` selects Winsock.
- **Linux:** put a file named `tigr_net_sys.tg` next to your program. Local files win over installed modules. It has one line:

```text
from tigr_net.linux.sys import *
```

Then build with `daomai build app.tg --target=linux -o app`.

To build one project for both systems, keep the two one-line files in two folders and pass the right one with `--path`. [`tests/select_linux`](../../tests/select_linux/tigr_net_sys.tg) in the repository is a working example (tests are not part of the installed package).

A library built on tigr_net should only `import tigr_net`; then it stays portable and the final program chooses. `platform()` returns `"windows"` or `"linux"`, and `os_error()` the raw errno or WSA number of the last failure.

## Differences on Windows

- Not available: `SO_BINDTODEVICE`, `OPT_MARK`, `OPT_REUSEPORT`, `OPT_RECVERR`, Unix datagram sockets, abstract names, `unix_pair`, the unprivileged ICMP socket.
- IPv4 multicast selects the interface with the `0.0.0.<index>` form; only index 0 has been exercised.
- `resolve_start` completes at once instead of running in the background.
- Known issue: interface address prefix lengths are wrong; see [network interfaces](interfaces.md).
- A refused connection to a closed port takes about 2 s, because the system retries. On Linux it fails at once.

## Made identical on purpose

The Windows layer hides these Winsock differences: a failed non-blocking connect is detected, UDP "connection reset" is switched off, an oversized datagram is cut as on Linux, and `SO_REUSEADDR` is never set on a listener. On Linux, sends use `MSG_NOSIGNAL`, so a broken pipe is an error code and not a signal. A wildcard IPv6 listener is dual stack on both.

## Limits on both

- Ancillary data (`IP_PKTINFO`, received TTL, the error queue) is not exposed: there is no `recvmsg`.
- IPv6 zone names such as `%eth0` parse and format, but only a numeric zone (interface index) reaches the socket.
- Raw sockets need root or `CAP_NET_RAW` on Linux and an administrator on Windows. On Windows only the refusal without elevation has been tested.
