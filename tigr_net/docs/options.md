# Socket options

## On an open socket

`Conn`, `Listener` and `PacketConn` have `set_opt(OPT_*, value)` and `get_opt(OPT_*)`. For a raw descriptor use `set_option(fd, opt, value)` and `get_option(fd, opt)`. The result is `0` (or the value), or `-code`.

| Option | Note |
|---|---|
| `OPT_NODELAY`, `OPT_KEEPALIVE`, `OPT_BROADCAST` | |
| `OPT_KEEPIDLE`, `OPT_KEEPINTVL`, `OPT_KEEPCNT` | keepalive timing in seconds, and probe count |
| `OPT_REUSEADDR`, `OPT_V6ONLY` | |
| `OPT_REUSEPORT` | Linux only |
| `OPT_RCVBUF`, `OPT_SNDBUF` | Linux reports twice the requested size |
| `OPT_TTL`, `OPT_HOPS6` | IPv4 TTL, IPv6 hop limit |
| `OPT_TOS`, `OPT_TCLASS6` | |
| `OPT_MCAST_TTL`, `OPT_MCAST_LOOP`, `OPT_MCAST_HOPS6`, `OPT_MCAST_LOOP6` | multicast |
| `OPT_HDRINCL` | the program writes the IPv4 header on a raw socket |
| `OPT_MARK` | Linux only, needs privilege |
| `OPT_RECVERR` | Linux only |

A missing option returns `-UNSUPPORTED`.

Shortcuts:

- `set_ttl(n)` on `Conn` and `PacketConn`, or `set_ttl(fd, n)`: picks TTL or hop limit by family.
- `Conn.set_buffers(rcv, snd)` and `PacketConn.set_buffers`: a negative value leaves that size unchanged.
- `Conn.set_keepalive_period(idle_s, interval_s, count)`: turns keepalive on.

## Before bind or connect

Some options must be set before `bind` or `connect`. Fill a `SockOpts` and pass it to `dial_opts`, `dial_sockaddr_opts`, `dial_begin`, `dial_ips`, `listen_opts`, `listen_packet_opts`, `listen_ip_opts` or `listen_icmp_dgram`.

Fields: `reuseaddr`, `reuseport`, `v6only`, `device`, `mark`, `rcvbuf`, `sndbuf`, `ttl`, `tos`, `keepalive`. Unset fields are `-1` (`""` for `device`). If one cannot be applied, the call fails with its error.

```tigr
from tigr_net import SockOpts, Listener, listen_opts, err_name, OPT_KEEPALIVE

def main() -> None:
    o: SockOpts = SockOpts()
    o.keepalive = 1
    o.rcvbuf = 65536
    ln: Listener = listen_opts("127.0.0.1:0", 8, o)
    print(err_name(ln.err))                        # OK
    print(ln.get_opt(OPT_KEEPALIVE) != 0)          # True
    ln.close()

main()
```

## TCP source IP

For `dial_opts`, `dial_sockaddr_opts`, `dial_begin` and `dial_ips`,
`SockOpts.source_ip` accepts a local IPv4 or IPv6 literal. The socket binds to
that address and an ephemeral port before connecting. The empty string leaves
source selection to the OS. A configured address of the wrong family, a
wildcard, or an address the OS refuses to bind causes that dial to fail.
Resolvers may still try other destinations of the same family. Listener and
packet socket options continue to use their explicit bind address.

## Bind to a device (Linux)

`bind_device(name)` on a socket object, `bind_to_device(fd, name)` or `SockOpts.device` use `SO_BINDTODEVICE`. `""` removes the restriction. Errors: `-NODEV` for an unknown interface, `-ACCESS` without privilege, `-UNSUPPORTED` on Windows.
