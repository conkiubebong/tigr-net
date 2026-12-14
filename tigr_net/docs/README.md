# tigr-net documentation

Start with the [quick start](quick-start.md).

| Page | Covers |
|---|---|
| [Quick start](quick-start.md) | install, build, a first client and server, results and errors |
| [Addresses](addresses.md) | IP addresses, CIDR prefixes, `ip:port`, host and port text |
| [TCP](tcp.md) | `dial`, `listen`, `Conn`, `Listener`, deadlines |
| [UDP, multicast and raw sockets](datagrams.md) | `PacketConn`, multicast, raw IP and ICMP sockets |
| [Unix domain sockets](unix-sockets.md) | stream and datagram sockets by path or abstract name |
| [Socket options](options.md) | `OPT_*`, `SockOpts`, bind to a device |
| [Event loops](event-loop.md) | `Poller`, non-blocking read, write, accept and connect |
| [Name resolution](dns.md) | `resolve`, `resolve_start`, your own resolver |
| [Network interfaces](interfaces.md) | interfaces and their addresses |
| [Platforms](platforms.md) | choosing Windows or Linux, differences, limits |
| [Errors and troubleshooting](errors.md) | error codes, common problems |
| [Developing tigr-net](developers.md) | design, tests, performance, origin |

The [module map](../MODULE_MAP.md) lists each source file and its public names.
