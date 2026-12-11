// gen.go writes tests/vectors/golden.tsv: known answers of Go's net/netip and net for a corpus
// of inputs. Run from the repository root:  go run tests/golden/gen.go > tests/vectors/golden.tsv
// Space in an input is written <SP>, a tab is not used. Fields are separated by one tab.
package main

import (
	"fmt"
	"math/rand"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

func q(s string) string { return strings.ReplaceAll(s, " ", "<SP>") }

func b(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// message of an error without Go's "ParseAddr(...): " prefix and without the "(at ...)" suffix.
func msg(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if i := strings.Index(s, "): "); i >= 0 && (strings.HasPrefix(s, "ParseAddr(") || strings.HasPrefix(s, "netip.ParsePrefix(")) {
		s = s[i+3:]
	}
	if i := strings.Index(s, " (at \""); i >= 0 {
		s = s[:i]
	}
	return s
}

func row(f ...string) { fmt.Println(strings.Join(f, "\t")) }

func ipRow(in string) {
	a, err := netip.ParseAddr(strings.ReplaceAll(in, "<SP>", " "))
	if err != nil {
		row("ip", in, msg(err))
		return
	}
	flags := b(a.Is4()) + b(a.Is6()) + b(a.Is4In6()) + b(a.IsLoopback()) + b(a.IsPrivate()) +
		b(a.IsLinkLocalUnicast()) + b(a.IsLinkLocalMulticast()) + b(a.IsInterfaceLocalMulticast()) +
		b(a.IsMulticast()) + b(a.IsUnspecified()) + b(a.IsGlobalUnicast())
	nx, pv := "invalid IP", "invalid IP"
	if n := a.Next(); n.IsValid() {
		nx = n.String()
	}
	if p := a.Prev(); p.IsValid() {
		pv = p.String()
	}
	row("ip", in, "", a.String(), a.StringExpanded(), flags, a.Unmap().String(), a.Zone(), nx, pv, strconv.Itoa(a.BitLen()))
}

func pfxRow(in string) {
	p, err := netip.ParsePrefix(strings.ReplaceAll(in, "<SP>", " "))
	if err != nil {
		row("pfx", in, msg(err))
		return
	}
	row("pfx", in, "", p.String(), p.Masked().String(), strconv.Itoa(p.Bits()), b(p.IsSingleIP()))
}

func apRow(in string) {
	p, err := netip.ParseAddrPort(strings.ReplaceAll(in, "<SP>", " "))
	if err != nil {
		row("ap", in, msg(err))
		return
	}
	row("ap", in, "", p.String())
}

func hpRow(in string) {
	h, p, err := net.SplitHostPort(in)
	if err != nil {
		e := err.Error()
		// "address X: why" -> why
		if i := strings.LastIndex(e, ": "); i >= 0 {
			e = e[i+2:]
		}
		row("hp", in, "", "", e)
		return
	}
	row("hp", in, h, p, "")
}

func main() {
	ips := []string{
		// IPv4
		"0.0.0.0", "1.2.3.4", "127.0.0.1", "10.1.2.3", "172.15.255.255", "172.16.0.0", "172.31.255.255", "172.32.0.0",
		"192.168.0.1", "169.254.1.1", "224.0.0.1", "224.0.1.1", "239.255.255.255", "255.255.255.255", "100.64.0.1",
		"1.2.3", "1.2.3.4.5", "1.2.3.", ".1.2.3", "1..2.3", "256.1.1.1", "1.1.1.256", "01.2.3.4", "1.2.3.04", "1.2.3.0",
		"1.2.3.a", "a.b.c.d", "0x7f.0.0.1", "1.2.3.4<SP>", "<SP>1.2.3.4", "1.2.3.4/8", "1.2.3.-4", "+1.2.3.4",
		"999.999.999.999", "1234.1.1.1", "", "<SP>", "1", "12345", "1.2.3.4:80",
		// IPv6
		"::", "::1", "::2", "1::", "1::1", "2001:db8::1", "2001:DB8::1", "2001:0db8:0000:0000:0000:0000:0000:0001",
		"2001:db8:0:0:1:0:0:1", "2001:0:0:1:0:0:0:1", "1:0:0:2:0:0:3:4", "1:2:3:4:5:6:7:8", "1:2:3:4:5:6:7::", "::2:3:4:5:6:7:8",
		"1:2:3:4:5:6::8", "1:0:3:4:5:6:7:8", "0:0:0:0:0:0:0:1", "0:0:0:0:0:0:0:0", "fe80::1", "fe80::1%eth0", "fe80::1%en0.1",
		"fe80::1%", "fe80::1%%", "%eth0", "::1%lo", "febf::1", "fec0::1", "fc00::1", "fd12:3456:789a::1", "fb00::1", "ff00::1",
		"ff01::1", "ff02::1", "ff05::1", "ff0e::1", "2000::1", "3fff:ffff::", "::ffff:1.2.3.4", "::ffff:0:1.2.3.4", "::ffff:127.0.0.1",
		"::ffff:10.0.0.1", "::ffff:169.254.1.1", "::ffff:224.0.0.1", "::ffff:255.255.255.255", "::ffff:0.0.0.0", "::FFFF:1.2.3.4",
		"::ffff:1.2.3.4%eth0", "::1.2.3.4", "64:ff9b::192.0.2.33", "1:2:3:4:5:6:1.2.3.4", "1:2:3:4:5:6:7:1.2.3.4", "1:2:3:4:5:1.2.3.4",
		"1::1.2.3.4", "::1.2.3.04", "::1.2.3", "1.2.3.4::", "::1.2.3.4.5",
		"1::2::3", ":1", "1:", ":::", "::::", "1::2:", ":1::2", "12345::", "1:2:3:4:5:6:7:8:9", "1:2:3:4:5:6:7", "1:2:3:4:5:6:7:8::",
		"::1:2:3:4:5:6:7:8", "::g", "g::", "1::2:3:4:5:6:7:8", "1:2:3:4:5:6:7::8", "0000::", "00000::", "1::0000", "1::00000",
		"::ffff", "ffff::", "1:2", "1:2:3:4:5:6:7:8%", "<SP>::1", "::1<SP>", "[::1]", "::1/128", "::0x1", "1:2:3:4:5:6:7:8%zone",
		"2001:db8::", "2001:db8:0:1::", "2001:db8:0:0:1::", "1:0:0:0:2:0:0:3", "1:0:0:2:0:0:0:3", "0:1:0:0:0:0:0:0", "0:0:1:0:0:0:0:0",
		"1:0:2:0:3:0:4:0", "1:0:0:0:0:0:0:0", "0:0:0:0:0:0:0:ffff", "::ffff:ffff", "1:0:0:2:3:4:5:6",
		"zz", "hello", "::ffff:1.2.3.4.5", "%", "1%", ":%", "::%x", "a:b:c:d:e:f:1:2",
	}
	r := rand.New(rand.NewSource(20261212))
	for i := 0; i < 120; i++ {
		var o [16]byte
		for j := range o {
			o[j] = byte(r.Intn(256))
		}
		// bias towards zero runs and well-known prefixes
		switch r.Intn(5) {
		case 0:
			for j := 2; j < 14; j++ {
				if r.Intn(3) != 0 {
					o[j] = 0
				}
			}
		case 1:
			for j := 0; j < 10; j++ {
				o[j] = 0
			}
			o[10], o[11] = 255, 255
		case 2:
			o[0], o[1] = 0xfe, 0x80
		case 3:
			o[0] = 0xfd
		}
		ips = append(ips, netip.AddrFrom16(o).String())
		ips = append(ips, netip.AddrFrom4([4]byte{o[0], o[1], o[2], o[3]}).String())
	}
	for _, s := range ips {
		ipRow(s)
	}

	pfxs := []string{
		"10.0.0.0/8", "10.1.2.3/8", "192.168.1.0/24", "192.168.1.77/24", "0.0.0.0/0", "1.2.3.4/32", "1.2.3.4/31", "1.2.3.4/33",
		"1.2.3.4/-1", "1.2.3.4/+8", "1.2.3.4/08", "1.2.3.4/0", "1.2.3.4/00", "1.2.3.4/", "1.2.3.4", "/8", "1.2.3.4/8/8", "1.2.3.4/x",
		"1.2.3.4/ 8", "1.2.3.4/8<SP>", "2001:db8::/32", "2001:db8::1/32", "::/0", "::1/128", "::1/129", "::ffff:1.2.3.4/104",
		"::ffff:1.2.3.4/96", "fe80::1%eth0/64", "fe80::/10", "fc00::/7", "ff00::/8", "1.2.3.4/999999999999", "1.2.3.4/129",
		"172.16.0.0/12", "172.16.5.5/12", "100.64.0.0/10", "224.0.0.0/4", "2001:db8:1:2:3:4:5:6/65", "2001:db8:1:2:3:4:5:6/7",
		"2001:db8:1:2:3:4:5:6/127", "255.255.255.255/31", "128.0.0.0/1", "127.0.0.1/7", "::/1", "8000::/1", "a:b::/17",
	}
	for _, s := range pfxs {
		pfxRow(s)
	}

	// contains / overlaps over a matrix of prefixes and addresses
	cp := []string{"10.0.0.0/8", "192.168.1.0/24", "0.0.0.0/0", "1.2.3.4/32", "1.2.3.5/31", "172.16.0.0/12", "2001:db8::/32", "::/0",
		"::1/128", "fe80::/10", "::ffff:0:0/96", "::ffff:10.0.0.0/104", "fc00::/7", "10.1.0.0/17", "127.0.0.0/7", "2001:db8:1:2::/65", "224.0.0.0/4"}
	ca := []string{"10.255.255.255", "11.0.0.0", "192.168.1.255", "192.168.2.0", "1.2.3.4", "1.2.3.5", "1.2.3.6", "172.31.255.255", "172.32.0.0",
		"2001:db8::1", "2001:db9::", "::1", "::2", "::", "fe80::1", "fe80::1%eth0", "febf::1", "fec0::", "::ffff:10.1.1.1", "::ffff:1.2.3.4",
		"fd00::1", "10.1.127.255", "10.1.128.0", "127.255.255.255", "128.0.0.0", "2001:db8:1:2:7fff::", "2001:db8:1:2:8000::", "239.1.1.1"}
	for _, ps := range cp {
		for _, as := range ca {
			p := netip.MustParsePrefix(ps)
			a := netip.MustParseAddr(as)
			row("cont", ps, as, b(p.Contains(a)))
		}
	}
	for _, x := range cp {
		for _, y := range cp {
			row("ovl", x, y, b(netip.MustParsePrefix(x).Overlaps(netip.MustParsePrefix(y))))
		}
	}
	// compare
	cc := []string{"0.0.0.0", "1.2.3.4", "1.2.3.5", "255.255.255.255", "::", "::1", "::ffff:1.2.3.4", "fe80::1", "fe80::1%a", "fe80::1%b", "2001:db8::1", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff"}
	for _, x := range cc {
		for _, y := range cc {
			row("cmp", x, y, strconv.Itoa(netip.MustParseAddr(x).Compare(netip.MustParseAddr(y))))
		}
	}
	// prefix compare
	pp := []string{"10.0.0.0/8", "10.0.0.0/9", "10.1.0.0/8", "9.0.0.0/8", "::/0", "::/1", "0.0.0.0/0", "10.1.2.3/8"}
	for _, x := range pp {
		for _, y := range pp {
			row("pcmp", x, y, strconv.Itoa(netip.MustParsePrefix(x).Compare(netip.MustParsePrefix(y))))
		}
	}

	aps := []string{"1.2.3.4:80", "1.2.3.4:0", "1.2.3.4:65535", "1.2.3.4:65536", "1.2.3.4:-1", "1.2.3.4:+1", "1.2.3.4:080", "1.2.3.4:", "1.2.3.4", ":80", "[::1]:80",
		"[::1]:0", "[::1]", "::1:80", "[1.2.3.4]:80", "[::ffff:1.2.3.4]:80", "[fe80::1%eth0]:8080", "[fe80::1%]:80", "[::1:80", "::1]:80", "[]:80", "[:80", "1.2.3.4:80:90",
		"1.2.3.4:http", "localhost:80", "[::1]:99999", "1.2.3.4:6 5", "<SP>1.2.3.4:80", "1.2.3.4:80<SP>", "[2001:db8::1]:443", "[::]:1", "0.0.0.0:0", "[::1]x:80", "256.0.0.1:1"}
	for _, s := range aps {
		apRow(s)
	}

	hps := []string{"example.com:80", "127.0.0.1:8080", "[::1]:80", "[fe80::1%eth0]:80", ":80", "host:", "host", "[::1]", "[::1]:", "[::1", "::1:80", "a:b:c", "[a]:b:c",
		"[::1]:80:90", "[::1]x:80", "host:[80", "ho[st:80", "host]:80", "[host]]:80", "[[::1]]:80", "x:y", "[]:80", "1.2.3.4:80", "foo.bar:http", "[::1]:http", "::1", ":", "[:]:1", "[::1]:", "a]:80"}
	for _, s := range hps {
		hpRow(s)
	}

	jps := [][2]string{{"example.com", "80"}, {"::1", "80"}, {"fe80::1%eth0", "80"}, {"1.2.3.4", "0"}, {"", "80"}, {"host", ""}, {"[::1]", "80"}, {"a:b", "c"}}
	for _, j := range jps {
		row("join", j[0], j[1], net.JoinHostPort(j[0], j[1]))
	}
}
