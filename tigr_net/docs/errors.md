# Errors and troubleshooting

A failed call returns `-code`. `err_name(r)` gives the name below (`"OK"` for `r >= 0`). `is_timeout(r)` and `is_wouldblock(r)` test the two common cases. `os_error()` gives the raw errno or WSA number.

| Constant | Name | Meaning |
|---|---|---|
| `NET_E_WOULDBLOCK` | WOULDBLOCK | nothing to do now (non-blocking calls) |
| `NET_E_TIMEOUT` | TIMEOUT | the deadline passed |
| `NET_E_EOF` | EOF | the peer closed before the requested bytes arrived |
| `NET_E_CLOSED` | CLOSED | already closed locally |
| `NET_E_REFUSED` | REFUSED | connection refused |
| `NET_E_RESET` | RESET | reset by peer |
| `NET_E_ABORTED` | ABORTED | aborted |
| `NET_E_ADDRINUSE` | ADDRINUSE | address in use |
| `NET_E_ADDRNOTAVAIL` | ADDRNOTAVAIL | address not available here |
| `NET_E_NETUNREACH` | NETUNREACH | network unreachable |
| `NET_E_HOSTUNREACH` | HOSTUNREACH | host unreachable |
| `NET_E_NOTCONN` | NOTCONN | not connected |
| `NET_E_PIPE` | PIPE | broken pipe |
| `NET_E_INVAL` | INVAL | invalid argument |
| `NET_E_ACCESS` | ACCESS | permission denied |
| `NET_E_MFILE` | MFILE | too many open sockets or files |
| `NET_E_NOBUFS` | NOBUFS | out of buffer space or memory |
| `NET_E_MSGSIZE` | MSGSIZE | datagram too large |
| `NET_E_BADADDR` | BADADDR | address text cannot be used |
| `NET_E_NOHOST` | NOHOST | name resolution failed |
| `NET_E_UNSUPPORTED` | UNSUPPORTED | not supported on this system |
| `NET_E_INTR` | INTR | interrupted |
| `NET_E_AGAIN` | AGAIN | temporary name resolution failure |
| `NET_E_NOENT` | NOENT | no such file (Unix socket path) |
| `NET_E_NODEV` | NODEV | no such network interface |
| `NET_E_OTHER` | OTHER | any other system error |

## Troubleshooting

**`daomai run` fails on a program that opens sockets.** `daomai run` has no FFI. Use `daomai build`.

**A Linux build rejects Winsock calls.** Add the Linux selector file; see [platforms](platforms.md).

**`ACCESS` from `listen_ip`.** Raw sockets need root or `CAP_NET_RAW` (Linux) or an administrator (Windows). For ping on Linux, see `listen_icmp_dgram` in [datagrams](datagrams.md).

**Reads time out at once after a pause.** A deadline is a fixed instant. Set it again before the next operation; see [TCP](tcp.md).

**`ADDRINUSE` from `listen_unix`.** The path exists already, for example after a crash. Remove the file.

**A connection to a closed port takes about 2 s on Windows.** This is the system retrying.
