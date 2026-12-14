# Network interfaces

| Call | Meaning |
|---|---|
| `interfaces()` -> `list[Iface]` | ordered by index; empty when the system call fails |
| `interface_by_name(name)`, `interface_by_index(n)` | an `Iface` with `index == 0` when there is none |
| `interface_addrs()` -> `list[Prefix]` | every address of every interface |

`Iface` fields: `index`, `name`, `mtu`, `flags`, `hw` (octets, empty for loopback or tunnel) and `addrs` (prefixes that keep the host bits, as Go `net.Interface.Addrs`).

Methods: `is_up()`, `is_running()`, `is_loopback()`, `is_multicast()`, `is_broadcast()`, `is_point_to_point()`, `hw_text()` (`"aa:bb:cc:dd:ee:ff"`) and `flags_text()` (Go's `Flags.String()`). The flag bits are `IFACE_UP`, `IFACE_BROADCAST`, `IFACE_LOOPBACK`, `IFACE_POINTTOPOINT`, `IFACE_MULTICAST` and `IFACE_RUNNING`.

```tigr
from tigr_net import Iface, interfaces

def main() -> None:
    all: list[Iface] = interfaces()
    for f in all:
        print(str(f.index) + " " + f.name + " mtu " + str(f.mtu) + " " + f.flags_text())
        for a in f.addrs:
            print("    " + a.text())

main()
```

**Known issue on Windows:** the prefix length of an address in `addrs` and `interface_addrs()` is wrong (for example `/32` for an address that the system reports as `/16`). The addresses themselves are read correctly; only `127.0.0.1/8` and `::1/128` were seen to have the right length. Do not use these prefix lengths for subnet decisions on Windows. The cause is that the Windows layer reads `OnLinkPrefixLength` at the wrong offset.

The Linux test compares this listing with Go `net.Interfaces()` inside a network namespace (index, name, MTU, flags, hardware address and addresses).
