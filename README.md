# tigr_net

Networking for Tigr on Windows x64 and Linux x64: IP, CIDR and socket address types, TCP, UDP, Unix domain and raw sockets, socket options, multicast, interface listing and a poll based readiness loop. No dependencies.

## Install

```sh
daomai install tigr_net
```

## Quick start

```tigr
from tigr_net import listen, dial, err_name

ln = listen("127.0.0.1:0", 16)            # port 0: the system picks a free port
c = dial("127.0.0.1:" + str(ln.addr().port), 3000)  # timeout in ms
s = ln.accept()
c.write_text("hello")
buf: list[u8] = []
i = 0
while i < 16:
    buf.append(u8(0))
    i += 1
n = s.read(buf, 0, 16)
print(n)                                   # 5
print(err_name(n))                         # OK
```

Sockets need a native build: `daomai build app.tg -o app.exe`. The address types also work under `daomai run`.

For Linux, put a one-line `tigr_net_sys.tg` next to your program. See [platforms](tigr_net/docs/platforms.md).

## Imports

| Import | Gives | Page |
|---|---|---|
| `tigr_net` | the whole API | [documentation index](tigr_net/docs/README.md) |
| `tigr_net.addr` | the address types alone, no operating system calls | [Addresses](tigr_net/docs/addresses.md) |
| `tigr_net_sys` | selects the operating system layer (Windows by default) | [Platforms](tigr_net/docs/platforms.md) |

macOS and Android are not implemented.

Licence: MIT or Apache-2.0 ([MIT](tigr_net/LICENSE-MIT), [Apache-2.0](tigr_net/LICENSE-APACHE)). The address code is a port of Go code, [BSD-3-Clause](tigr_net/LICENSE-UPSTREAM).
