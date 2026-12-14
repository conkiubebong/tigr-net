# Addresses

`tigr_net.addr` holds the address types. It makes no operating system call, so it works on every back end, including `daomai run`. `tigr_net` re-exports the same names.

The data model and text rules are a port of Go `net/netip`, `net.SplitHostPort` and `net.JoinHostPort`.

```tigr
from tigr_net.addr import parse_ip, parse_ip_ex, parse_prefix, parse_sockaddr, split_host_port, join_host_port

def main() -> None:
    ip = parse_ip("2001:DB8:0:0:0:0:0:1")
    print(ip.text())                                        # 2001:db8::1
    print(ip.text_expanded())                               # 2001:0db8:0000:0000:0000:0000:0000:0001
    print(parse_ip_ex("01.2.3.4").err)                      # IPv4 field has octet with leading zero
    net = parse_prefix("10.0.0.0/8")
    print(str(net.contains(parse_ip("10.9.8.7"))))          # True
    a = parse_sockaddr("[::1]:8080")
    print(a.ip.text() + " " + str(a.port))                  # ::1 8080
    hp = split_host_port("example.com:80")
    print(hp.host + " " + hp.port)                          # example.com 80
    print(join_host_port("fe80::1", "53"))                  # [fe80::1]:53

main()
```

## IpAddr

| Member | Meaning |
|---|---|
| `parse_ip(text)` | the address, or the invalid address (`is_valid()` false) |
| `parse_ip_ex(text)` -> `IpParse` | `ip` and `err` (Go's message, `""` on success) |
| `ip_v4(a, b, c, d)`, `ip_from_octets(list)` | build from 4 or 16 octets |
| `ip_invalid()`, `ip_unspecified_v4()`, `ip_unspecified_v6()`, `ip_loopback_v4()`, `ip_loopback_v6()` | constants |
| `text()`, `ip_text(ip)` | dotted quad or RFC 5952 form, `::ffff:a.b.c.d` for 4-in-6, `%zone` suffix; `"invalid IP"` for the invalid value |
| `text_expanded()` | IPv6 with all groups written out |
| `is_valid`, `is_v4`, `is_v6`, `is_4in6`, `bit_len` | family |
| `is_unspecified`, `is_loopback`, `is_private`, `is_multicast`, `is_link_local_unicast`, `is_link_local_multicast`, `is_interface_local_multicast`, `is_global_unicast` | classification, same rules as Go (private addresses still count as global unicast) |
| `unmap()`, `as16()`, `octets()`, `group(i)`, `with_zone(z)` | conversions |
| `next()`, `prev()` | neighbours; invalid past either end |
| `compare(o)`, `equals(o)` | invalid first, then IPv4, then IPv6; then octets and zone |

## Prefix

`parse_prefix("10.0.0.0/8")` keeps the host bits, as Go `netip.ParsePrefix` does. Zones are refused. An invalid prefix has `bits == -1`.

| Member | Meaning |
|---|---|
| `parse_prefix(text)`, `parse_prefix_ex(text)` -> `PrefixParse` | parse, with the error message in the `_ex` form |
| `prefix_from(ip, bits)` | keep the host bits |
| `ip_prefix(ip, bits)` | clear the host bits |
| `prefix_invalid()` | the invalid prefix |
| `masked()`, `contains(ip)`, `overlaps(p)`, `compare(p)`, `text()`, `is_valid()`, `is_single_ip()` | an IPv4 address never matches an IPv6 prefix, and an address with a zone never matches |

## SockAddr and host:port

| Member | Meaning |
|---|---|
| `SockAddr(ip, port)` | like Go `netip.AddrPort`; `text()`, `is_valid()`, `equals()`, `compare()` |
| `parse_sockaddr(text)`, `parse_sockaddr_ex(text)` -> `SockAddrParse` | `"1.2.3.4:80"` or `"[::1]:80"`, numeric only |
| `sockaddr_invalid()` | the invalid socket address |
| `parse_port(text)` | 0 to 65535, or -1 |
| `split_host_port(text)` -> `HostPort` | `host`, `port` (text) and `err` |
| `join_host_port(host, port)` | brackets a host that contains a colon |

`sa_encode(SockAddr)` and `sa_decode(bytes)`, exported by `tigr_net`, convert to and from the system `sockaddr` bytes. Only numeric IPv6 zones reach the socket.
