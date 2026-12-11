# tigr-net

Portable TCP and UDP sockets, IP address types, CIDR prefixes, DNS resolution, network interface enumeration and a level-triggered readiness poller for Windows x64 and Linux x64.

## Install

```
daomai install tigr-net
```

## Quick start

```tigr
import tigr_net

# TCP client
conn = tigr_net.dial("example.com:80", 5000)
if conn.err < 0:
    print("connect failed:", conn.err)
    exit(1)
conn.write_text("GET / HTTP/1.0\r\nHost: example.com\r\n\r\n")
buf: list[u8] = [u8(0)] * 4096
n = conn.read(buf, 0, 4096)
conn.close()

# TCP server
ln = tigr_net.listen(":8080", 128)
c = ln.accept()
c.write_text("hello\n")
c.close()
ln.close()

# UDP
pc = tigr_net.listen_packet(":0")
addr = tigr_net.parse_sockaddr("127.0.0.1:9000")
pc.send_to(buf, 0, 5, addr)
pc.close()

# DNS resolution
rs = tigr_net.resolve("example.com")
if rs.err == 0:
    for ip in rs.ips:
        print(tigr_net.ip_text(ip))
```

## API

### `dial(addr: str, timeout_ms: int) -> Conn`
Connect to `"host:port"`. Resolves names and tries every address. Nagle off.

### `listen(addr: str, backlog: int) -> Listener`
Listen for TCP connections on `"host:port"`. Port 0 picks a free port.

### `listen_packet(addr: str) -> PacketConn`
Bind a UDP socket to `"host:port"`.

### `dial_udp(addr: str) -> PacketConn`
A UDP socket with a fixed peer; use `read` / `write` instead of `recv_from` / `send_to`.

### `dial_sockaddr(to: SockAddr, timeout_ms: int) -> Conn`
Connect to a resolved socket address.

### `resolve(host: str) -> Resolved`
Blocking DNS lookup. Returns `Resolved` with `ips: list[IpAddr]` and `err: int`.

### `resolve_start(host: str) -> ResolveJob`
Non-blocking DNS lookup. Call `job.poll()` until it returns 1, then `job.result()`.

### `interfaces() -> list[Iface]`
All network interfaces ordered by index.

### `interface_by_name(name: str) -> Iface`
Find an interface by name.

### `hosts_set(host: str, ips: list[IpAddr]) -> None`
Override DNS for a hostname in this process.

### `hosts_get(host: str) -> list[IpAddr]`
Return addresses stored with `hosts_set`.

### `parse_ip(text: str) -> IpAddr`
Parse an IPv4 or IPv6 address literal.

### `parse_sockaddr(text: str) -> SockAddr`
Parse `"host:port"` or `"[::1]:port"` into a socket address.

### `ip_text(ip: IpAddr) -> str`
Format an IP address as text.

### `now_ms() -> int`
Monotonic milliseconds; only differences are meaningful.

### `sleep_ms(ms: int) -> None`
Sleep for ms milliseconds.

### `Conn`
A connected TCP stream. Key methods: `read(buf, off, n)`, `write(buf, off, n)`, `write_text(text)`, `read_full(buf, off, n)`, `set_deadline(timeout_ms)`, `close()`. Fields: `fd`, `err`.

### `Listener`
A listening TCP socket. Key methods: `accept() -> Conn`, `try_accept() -> Conn`, `addr() -> SockAddr`, `close()`. Field: `err`.

### `PacketConn`
A UDP socket. Key methods: `recv_from(buf, off, n)`, `send_to(buf, off, n, to)`, `set_deadline(timeout_ms)`, `close()`. Field: `from_addr: SockAddr`.

### `Poller`
Level-triggered readiness over multiple sockets. Methods: `add(fd, token, interest)`, `wait(timeout_ms)`, `token(i)`, `events(i)`, `remove(fd)`.

### `IpAddr`
An IPv4 or IPv6 address. Fields: `fam` (4 or 6), `b: list[int]`, `zone: str`. Methods: `is_valid()`, `is_v4()`, `is_v6()`, `is_multicast()`.

### `SockAddr`
A socket address. Fields: `ip: IpAddr`, `port: int`. Method: `is_valid()`.

### `Iface`
A network interface. Fields: `index`, `name`, `mtu`, `flags`, `hw`, `addrs`. Methods: `is_up()`, `is_loopback()`, `hw_text()`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
