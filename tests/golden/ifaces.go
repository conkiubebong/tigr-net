// Dumps net.Interfaces() in the format of tests/ifaces_dump.tg, the oracle for the interface
// listing: "index name mtu flags hw addr,addr,..." (addresses sorted).
package main

import (
	"fmt"
	"net"
	"sort"
	"strings"
)

func main() {
	ifs, err := net.Interfaces()
	if err != nil {
		panic(err)
	}
	for _, f := range ifs {
		addrs, _ := f.Addrs()
		var as []string
		for _, a := range addrs {
			as = append(as, a.String())
		}
		sort.Strings(as)
		fmt.Printf("%d %s %d %s %s %s\n", f.Index, f.Name, f.MTU, f.Flags.String(), f.HardwareAddr.String(), strings.Join(as, ","))
	}
}
