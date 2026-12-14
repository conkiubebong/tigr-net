# UDP, multicast and raw sockets

## UDP

| Call | Meaning |
|---|---|
| `listen_packet(addr)` -> `PacketConn` | a UDP socket bound to `"host:port"` (port 0: a free port) |
| `listen_packet_opts(addr, opts)` | with [socket options](options.md) |
| `dial_udp(addr)` -> `PacketConn` | a UDP socket with a fixed peer; use `read` and `write` |

`PacketConn` methods:

- `recv_from(buf, off, n)`, `try_recv_from(...)`: the datagram length. The sender is in `from_addr`.
- `send_to(buf, off, n, SockAddr)`: send one datagram. More than 65536 bytes returns `-MSGSIZE`.
- `read`, `write`: for `dial_udp` sockets.
- `set_deadline`, `set_read_deadline`, `set_write_deadline`, `local_addr()`, `close()`.
- `set_broadcast(on)`, `set_buffers`, `set_ttl`, `set_opt`, `get_opt`, `bind_device`.

An empty datagram is valid and returns 0. A datagram longer than the buffer range is cut to it, on both systems. On Windows, an earlier "port unreachable" is not reported as a receive error.

```tigr
from tigr_net import PacketConn, listen_packet, dial_udp

def main() -> None:
    server: PacketConn = listen_packet("127.0.0.1:0")
    client: PacketConn = dial_udp("127.0.0.1:" + str(server.local_addr().port))
    msg: list[u8] = [u8(104), u8(105)]
    client.write(msg, 0, 2)

    buf: list[u8] = [u8(0), u8(0), u8(0), u8(0)]
    server.set_read_deadline(3000)
    n: int = server.recv_from(buf, 0, 4)
    print(n)                                  # 2
    server.send_to(buf, 0, n, server.from_addr)
    client.set_read_deadline(3000)
    print(client.read(buf, 0, 4))             # 2

    client.close()
    server.close()

main()
```

## Multicast

IPv4 and IPv6:

- `PacketConn.join_group(ip, ifindex)`, `leave_group(ip, ifindex)`: index 0 lets the system choose.
- `set_multicast_interface(ifindex)`, `set_multicast_loop(on)`, `set_multicast_ttl(n)`.
- The same on a raw descriptor: `join_multicast(fd, ip, ifindex)`, `leave_multicast`, `set_multicast_interface(fd, ifindex)`.

A group that is not a multicast address returns `-INVAL`. Find interface indexes with [`interfaces()`](interfaces.md). On Windows only index 0 has been exercised for IPv4.

## Raw IP sockets

`listen_ip(network, addr)` and `listen_ip_opts(network, addr, opts)` return a `PacketConn`, like Go `net.ListenPacket("ip4:icmp", ..)`.

- `network` is `"ip4:PROTO"` or `"ip6:PROTO"`, for example `"ip4:icmp"`, `"ip6:ipv6-icmp"` or `"ip4:89"`.
- `addr` is a local address literal, or `""` for any.
- `ip_protocol(name)` returns the protocol number, or -1.
- They need root or `CAP_NET_RAW` on Linux and an administrator on Windows; otherwise `err` is `-ACCESS`.
- A raw IPv4 socket delivers the IP header before the payload. IPv6 does not. The kernel adds the header on send unless `OPT_HDRINCL` is set.

## Unprivileged ICMP (Linux)

`listen_icmp_dgram(4 or 6, addr, opts)` opens a Linux "ping socket". The kernel owns the echo identifier and checksum and strips the IP header. The user's group must be inside `net.ipv4.ping_group_range` (root always may). On Windows it returns `-UNSUPPORTED`.
