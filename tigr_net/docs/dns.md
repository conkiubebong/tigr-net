# Name resolution

`dial`, `listen` and `dial_udp` accept names. You can also look names up yourself.

| Call | Meaning |
|---|---|
| `resolve(host)` -> `Resolved` | `ips` and `err`. Blocking system resolver; a literal never asks the system |
| `resolve_start(host)` -> `ResolveJob` | `poll()` (0 running, 1 done, or `-code`), `wait(timeout_ms)`, `result()`, `cancel()` |
| `hosts_set(host, ips)`, `hosts_get(host)` | names your program resolved itself; `resolve` and `dial` use them before the system resolver. An empty list removes the name |
| `dial_ips(ips, port, timeout_ms, opts)` | connect to addresses you already have |

`resolve_start` is asynchronous on Linux only: the system resolver runs on a glibc helper thread (`getaddrinfo_a`), so `/etc/hosts` and nsswitch keep working. On Windows the lookup completes inside `resolve_start` and `poll()` returns 1 at once.

After `cancel()`, the result has `err == -ABORTED`.

```tigr
from tigr_net import ResolveJob, Resolved, resolve_start, resolve, hosts_set, parse_ip, err_name

def main() -> None:
    hosts_set("db.internal", [parse_ip("127.0.0.1")])
    print(resolve("db.internal").ips[0].text())     # 127.0.0.1

    job: ResolveJob = resolve_start("localhost")
    job.wait(5000)
    r: Resolved = job.result()
    print(err_name(r.err))                          # OK

main()
```

This is the hook for a custom resolver such as a DNS or DNS-over-HTTPS module: resolve, store with `hosts_set`, then `dial("name:port")`.
