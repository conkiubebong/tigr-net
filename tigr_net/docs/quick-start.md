# Quick start

## Install and build

```sh
daomai install tigr-net
daomai build app.tg -o app.exe
```

Socket calls go to the operating system through FFI, so programs that open sockets must be built natively. `daomai run` has no FFI. The [address types](addresses.md) are pure and also work under `daomai run`.

On Linux you also need the one-line selector file described in [platforms](platforms.md).

## A client and a server

This program listens on a free loopback port, connects to itself and echoes one message.

```tigr
from tigr_net import Conn, Listener, listen, dial, err_name

def main() -> None:
    ln: Listener = listen("127.0.0.1:0", 16)      # port 0: a free port
    if ln.err < 0:
        print("listen: " + err_name(ln.err))
        return
    client: Conn = dial("127.0.0.1:" + str(ln.addr().port), 3000)
    if client.err < 0:
        print("dial: " + err_name(client.err))
        return
    server: Conn = ln.accept()

    client.write_text("ping")
    buf: list[u8] = []
    i: int = 0
    while i < 4:
        buf.append(u8(0))
        i += 1
    server.set_read_deadline(3000)
    n: int = server.read_full(buf, 0, 4)
    print(err_name(n) + " " + str(n))             # OK 4
    server.write(buf, 0, n)
    print(str(client.read_full(buf, 0, 4)))       # 4

    client.close()
    server.close()
    ln.close()

main()
```

## Results and errors

Nothing raises for a network failure.

- A call that can fail returns an `int`. `>= 0` is success (a byte count, a descriptor). `< 0` is `-NET_E_*`, the same on every operating system.
- A function that returns an object (`dial`, `listen`, ...) returns it with `err` set: `0` means usable.
- `err_name(r)` gives the short name, for example `"TIMEOUT"` or `"REFUSED"`.

See [errors](errors.md) for the full list.

## Next

[TCP](tcp.md), [UDP](datagrams.md), [event loops](event-loop.md).
