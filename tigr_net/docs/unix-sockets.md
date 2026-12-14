# Unix domain sockets

| Call | Meaning | Windows |
|---|---|---|
| `listen_unix(path, backlog)` -> `Listener` | stream server | paths only |
| `dial_unix(path, timeout_ms)` -> `Conn` | stream client: `-NOENT` when nothing is there, `-REFUSED` when nobody listens | paths only |
| `listen_unixgram(path)` -> `PacketConn` | datagram socket; `""` binds an automatic abstract name | not supported |
| `dial_unixgram(path, local)` -> `PacketConn` | datagram socket with a fixed peer; bind `local` so the peer can answer, `""` to send only | not supported |
| `unix_pair()` -> `list[Conn]` | two connected streams; empty on failure | not supported |

- A name starting with `@` is a Linux abstract name. No file is created.
- A path longer than 107 bytes gives `-BADADDR`.
- `close()` on a listener or a bound datagram socket removes its path, as in Go. A file that already exists at the path gives `-ADDRINUSE`.
- Names: `Conn.local_path()`, `Conn.remote_path()`, `Listener.addr_path()`, `PacketConn.local_path()`. After `recv_from`, the sender is in `from_path`. Send with `send_to_path(buf, off, n, name)`.
- `sa_encode_unix(path)` and `sa_decode_unix(bytes, length)` convert to and from `sockaddr_un`.

This example works on both systems. It creates `demo.sock` in the current folder and removes it on close.

```tigr
from tigr_net import Conn, Listener, listen_unix, dial_unix, err_name

def main() -> None:
    ln: Listener = listen_unix("demo.sock", 4)
    if ln.err < 0:
        print(err_name(ln.err))
        return
    client: Conn = dial_unix("demo.sock", 3000)
    server: Conn = ln.accept()
    client.write_text("unix")
    buf: list[u8] = [u8(0), u8(0), u8(0), u8(0)]
    server.set_read_deadline(3000)
    print(server.read_full(buf, 0, 4))     # 4
    client.close()
    server.close()
    ln.close()

main()
```
