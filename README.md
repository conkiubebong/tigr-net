# tigr-net

Portable IP, CIDR and socket address types, TCP and UDP sockets, `Conn` and `Listener`, and a
poll based readiness loop for Windows x64 and Linux x64. Every network module of the Tigr
ecosystem (HTTP, WebSocket, DNS, proxies, TLS transport) builds on it.

## Install

```sh
daomai install tigr-net
```

Imports: `tigr_net` (the API) and `tigr_net_sys` (which operating system layer is used).
No dependencies. Verified targets: windows-x64 (native build, run) and linux-x64 (native
build, run in WSL Debian). macOS (macos-x64, macos-arm64) and Android are **not implemented and
untested**: the sockaddr layout and constants differ and nothing here could verify them.

## Quick start

```python
from tigr_net import listen, dial, err_name

ln = listen("127.0.0.1:0", 16)            # port 0: the system picks a free port
port = ln.addr().port
c = dial("127.0.0.1:" + str(port), 3000)  # timeout in ms
s = ln.accept()
c.write_text("hello")
buf: list[u8] = []                         # any list[u8]
i = 0
while i < 16:
    buf.append(u8(0))
    i += 1
n = s.read(buf, 0, 16)                     # 5
print(n)
```

Build with `daomai build app.tg -o app.exe`. Sockets need a native build; `daomai run` has no
FFI. The address types in `tigr_net.addr` are pure and also work under `daomai run`.

## Choosing the operating system layer (read this once)

The Tigr compiler cannot pick code by target (no `sys.platform`, no conditional import), and a
Windows build cannot load `libc.so.6` while a Linux build rejects Winsock calls. So the socket
logic is written once (`tigr_net/sock.tg`) over a small system layer, and the program chooses
the layer with the file `tigr_net_sys.tg`:

* **Windows (default):** nothing to do, the installed `tigr_net_sys.tg` selects Winsock.
* **Linux:** put a file named `tigr_net_sys.tg` next to your program (local files win over
  installed modules) with one line:

  ```python
  from tigr_net.linux.sys import *
  ```

  then `daomai build app.tg --target=linux -o app`. For a project that builds for both, keep
  the two one-line files in two folders and pass the right one with `--path`.

Libraries built on tigr-net (`import tigr_net` only) stay portable; only the final program
chooses. `tests/select_linux/` is a working example.

## API

Every function that can fail returns an `int`: `>= 0` is success (bytes, a descriptor), `< 0`
is the error `-NET_E_*` (same on every OS). Constructors return the object with `err` set
(`0` = usable). Nothing raises for a network failure. `err_name(r)` gives `"TIMEOUT"`,
`"REFUSED"`, `"RESET"`, `"EOF"`, ...; `os_error()` the raw errno / WSA number.

| Call | Meaning |
| --- | --- |
| `dial(addr, timeout_ms) -> Conn` | connect to `"host:port"` (literal, `[v6]:port` or name; every resolved address is tried, sharing the timeout). TCP_NODELAY is on (like Go) |
| `dial_sockaddr(SockAddr, timeout_ms) -> Conn` | connect to a parsed address |
| `listen(addr, backlog) -> Listener` | `"127.0.0.1:0"`, `":8080"` (all interfaces, dual stack, IPv4 only if the system has no IPv6) |
| `Conn.read(buf, off, n)` | waits until the read deadline: bytes `> 0`, `0` = peer closed, `-TIMEOUT` |
| `Conn.read_full(buf, off, n)` | exactly `n` or `-EOF`; `conn.count` = bytes that arrived |
| `Conn.write(buf, off, n)` | all `n` bytes before the write deadline; `conn.count` = bytes sent also after failure |
| `Conn.write_text(s)` | UTF-8 bytes of `s` |
| `Conn.try_read` / `try_write` | one non-blocking attempt: `-WOULDBLOCK` when nothing can move (event loops) |
| `Conn.set_deadline(ms)`, `set_read_deadline`, `set_write_deadline` | absolute deadline `ms` from now (Go semantics), negative clears |
| `Conn.shutdown_write()`, `set_nodelay`, `set_keepalive`, `local_addr()`, `remote_addr()`, `close()` | |
| `Listener.accept()`, `try_accept()`, `set_deadline`, `addr()`, `close()` | `accept` returns a `Conn` (`err < 0` on failure) |
| `listen_packet(addr) -> PacketConn`, `dial_udp(addr)` | UDP; `recv_from` / `send_to` / `read` / `write`, `from_addr` of the last datagram, empty datagrams are valid, an oversized datagram is cut on both systems |
| `resolve(host) -> Resolved` | system resolver (blocking); literals never ask the system |
| `Poller()` | `add(fd, token, interest)`, `modify`, `remove`, `wait(timeout_ms)`, `token(i)`, `events(i)`; up to 255 sockets; level triggered |

Addresses (`tigr_net.addr`, also re-exported by `tigr_net`):

| Call | Meaning |
| --- | --- |
| `parse_ip(text) -> IpAddr`, `parse_ip_ex(text).err` | exactly Go `netip.ParseAddr`: no leading zeros, `::` rules, embedded IPv4, `%zone`; `err` holds Go's message |
| `IpAddr.text()`, `text_expanded()` | RFC 5952 form (`::ffff:1.2.3.4` for 4in6), zone suffix |
| `IpAddr.is_loopback / is_private / is_multicast / is_link_local_unicast / is_global_unicast / is_unspecified / ...`, `unmap()`, `next()`, `prev()`, `compare()` | same answers as Go |
| `parse_prefix(text) -> Prefix` | `"10.0.0.0/8"`; `contains(ip)`, `overlaps(p)`, `masked()`, `bits`, `compare()` |
| `parse_sockaddr(text) -> SockAddr` | `"1.2.3.4:80"`, `"[::1]:80"`; `.text()`, `.ip`, `.port` |
| `split_host_port`, `join_host_port` | Go `net.SplitHostPort` / `JoinHostPort` |

The `Conn` contract (`read`, `write`, `close`, deadlines, `local_addr`, `remote_addr`) is the
small interface wrappers (TLS, proxies, WebSocket) should mirror. It is a documented contract
and not a base class: the Linux back end of DaoMai 0.2.4 rejects virtual method calls.

## Design

* **One logic, two system layers.** `sock.tg` contains no OS call; `windows/sys.tg` and
  `linux/sys.tg` expose the same ~25 `sys_*` functions with portable error codes, so behaviour
  is identical, including the differences Winsock hides badly: a failed non-blocking connect
  (`select` except set), UDP `WSAECONNRESET` (SIO_UDP_CONNRESET off), `WSAEMSGSIZE` on a
  too short datagram buffer (cut like Linux), `SO_REUSEADDR` (set on Linux listeners, never
  on Windows where it allows port theft), `SIGPIPE` (`MSG_NOSIGNAL`), dual-stack wildcard
  (`IPV6_V6ONLY` off).
* **No per-call allocation.** The old `tigr-winsock` `ws_recv_some` allocated and zeroed a
  buffer of the caller's size on every call and the compiler packed it again for the FFI. Here
  each layer owns one native scratch block; a call copies only the bytes moved.
* **No threads:** every socket is non-blocking; "blocking" calls poll against an absolute
  deadline; `Poller` is the concurrency model.
* **Go semantics where Go is right** (write writes all, deadlines are absolute instants,
  `Conn.read` returns 0 at end of stream, `dial` tries every address) and `mio`'s token
  based `Poller`. `socket2`'s option surface is limited to what protocols need
  (nodelay, keepalive, broadcast, v6only, buffer sizes in the system layer).
* **Errors are ints,** not exceptions: a refused connection or a timeout is an ordinary result.
* Written in the subset the Linux back end compiles: no module `global`, no virtual calls, no
  floats, no `bytearray(n)`/`resize` (they are rejected there), and libc blocks come from
  `calloc` because `mem.alloc` crashes on Linux in DaoMai 0.2.4.

## Defects found in DaoMai 0.2.4 (worked around here)

* No way to choose code by target (no sys.platform, no conditional import), hence `tigr_net_sys.tg`.
* Linux back end: `mem.alloc` followed by `mem.write_u8` crashes (SIGSEGV); virtual method calls, `global` writes, `bytearray(n)`, `resize` are rejected; a `list[u8]` argument of a libc `@extern` crashes at the call (int addresses work).

## Limits

* IPv4 and IPv6 TCP and UDP only; no raw sockets, no multicast membership, no Unix sockets.
* IPv6 zone names (`fe80::1%eth0`) parse and format, but only numeric zones (interface index)
  reach the socket.
* Name resolution is blocking `getaddrinfo`; a non-blocking resolver belongs to the DNS module.
* `Poller` holds at most 255 sockets (one `poll` call).
* A refused connect to a closed port takes about 2 s on Windows (the stack retries after RST); 0 ms on Linux.
* macOS and Android: not implemented, untested.

## Performance (DaoMai 0.2.4, same machine, loopback, 64 KiB chunks)

| | windows-x64 | linux-x64 (WSL2) |
| --- | --- | --- |
| TCP loopback, one process, `try_write`/`try_read` | 159 MB/s | 140 MB/s |
| parse IPv6 + format + parse `ip:port` | 106,000 per second | 138,000 per second |

`daomai build tests/bench.tg ...` reproduces them.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1 -Daomai path\to\daomai.exe
```

* `tests/test_golden.tg`: 7,897 checks of address parsing, text, classification, prefixes,
  contains/overlaps, compare, `ip:port`, host/port split against `tests/vectors/golden.tsv`
  produced by running Go `net/netip` and `net` (`tests/golden/gen.go`, Go 1.27.4).
* Second oracle: Rust `std::net` (`IpAddr`/`SocketAddr` parse, rustc 1.100.1, `tests/golden/rust_check.rs`) agrees with Go on all 413 non-zone ip and ip:port rows of the corpus (parse success and canonical text); the only differences are the 8 inputs with an IPv6 zone, which Rust's std does not accept and Go and tigr_net do.
* `tests/test_sockets.tg`: 83 checks on real loopback sockets (ports from the system only):
  accept/dial, echo, read and write timeouts, partial writes, shutdown, refused connect, UDP,
  IPv6, wildcard listener, a 1 MiB transfer through a `Poller`. Run natively on Windows and
  as a Linux build in WSL Debian.

## Origin

Address model, text rules and semantics are a port of Go `net/netip`, `net.SplitHostPort` and
`net.JoinHostPort` (Go 1.27.4, BSD-3-Clause, `LICENSE-UPSTREAM`). The design also draws on
Rust `std::net`, `socket2` (MIT/Apache-2.0) and `mio` (MIT) for the socket and readiness
model; no code of those crates is copied.

License: MIT or Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`).
