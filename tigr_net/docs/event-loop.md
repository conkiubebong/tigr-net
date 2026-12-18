# Event loops

tigr_net uses no threads for its sockets. Every socket is non-blocking; a "blocking" call polls until its deadline. To serve many sockets, use a `Poller`.

## Poller

| Call | Meaning |
|---|---|
| `add(fd, token, interest)` | interest is `READABLE`, `WRITABLE` or both; `-INVAL` if already registered |
| `modify(fd, interest)`, `remove(fd)` | |
| `wait(timeout_ms)` | number of ready sockets, 0 on timeout, or `-code`; negative waits forever |
| `token(i)`, `events(i)` | the i-th ready socket; events are `EV_READ`, `EV_WRITE`, `EV_ERROR`, `EV_HUP` |
| `count()` | registered sockets |

It is level triggered (`poll` on Linux, `WSAPoll` on Windows). A socket with `EV_HUP` or `EV_ERROR` and read interest also reports `EV_READ`, so a reader sees the end of stream or the error from its read.

There is no limit on the number of sockets. `Poller` uses the portable
`poll`/`WSAPoll` path; on Linux its wait still inspects the registered array.
For a large idle-fanout Linux service, use `Epoller` instead.

## Linux Epoller

`Epoller` has the same registration and ready-entry API but uses level-triggered
`epoll`. The kernel returns only ready descriptors, so idle 100k--200k socket
sets do not require an `O(N)` scan on every loop. It is Linux-only; its
constructor reports `NET_E_UNSUPPORTED` on Windows. Call `close()` when the
owner shuts down.

```tigr
from tigr_net import Epoller, READABLE

p: Epoller = Epoller(1024)
if p.err == 0:
    p.add(fd, fd, READABLE)
    ready: int = p.wait(1000)
    i: int = 0
    while i < ready:
        print(p.token(i))
        i += 1
    p.close()
```

`wait_fd(fd, events, timeout_ms)` waits on a single socket and returns the `EV_*` bits.

## Example

```tigr
from tigr_net import Conn, Listener, Poller, listen, dial, READABLE, EV_READ

def main() -> None:
    ln: Listener = listen("127.0.0.1:0", 4)
    client: Conn = dial("127.0.0.1:" + str(ln.addr().port), 3000)
    p: Poller = Poller()
    p.add(ln.fd, 1, READABLE)
    server: Conn = Conn(-1, 0)
    buf: list[u8] = [u8(0), u8(0), u8(0), u8(0)]
    client.write_text("data")
    done: bool = False
    while not done:
        n: int = p.wait(3000)
        if n <= 0:
            break
        i: int = 0
        while i < n:
            if p.token(i) == 1:
                server = ln.try_accept()
                if server.err == 0:
                    p.add(server.fd, 2, READABLE)
            elif (p.events(i) & EV_READ) != 0:
                got: int = server.try_read(buf, 0, 4)
                if got >= 0:
                    print(got)                   # 4
                    p.remove(server.fd)
                    done = True
            i += 1
    client.close()
    server.close()
    ln.close()

main()
```

## Non-blocking connect

`dial_begin(SockAddr, SockOpts)` starts a connection without waiting. Register `conn.fd` for `WRITABLE`, then call `conn.finish_connect()` until it returns `0` (connected) or `-code`. It returns `1` while the handshake runs.

```tigr
from tigr_net import Conn, Listener, Poller, SockOpts, SockAddr, listen, dial_begin, err_name, WRITABLE

def main() -> None:
    ln: Listener = listen("127.0.0.1:0", 4)
    to: SockAddr = ln.addr()
    c: Conn = dial_begin(to, SockOpts())
    p: Poller = Poller()
    p.add(c.fd, 1, WRITABLE)
    r: int = 1
    while r == 1:
        p.wait(1000)
        r = c.finish_connect()
    print(err_name(r))        # OK
    c.close()
    ln.close()

main()
```

For a lookup that does not block, see [name resolution](dns.md). `now_ms()`, `now_us()` (monotonic, for round trip times) and `sleep_ms(ms)` help with timers.
