// Package hardcodedip reports hard-coded IP address literals.
package hardcodedip

import (
	"go/ast"
	"go/token"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports hard-coded IP addresses that should come from configuration.
var Analyzer = &analysis.Analyzer{
	Name: "hardcodedip",
	Doc:  "reports hard-coded IP address literals",
	Run:  run,
}

var documentationNetworks = []netip.Prefix{
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("2001:db8::/32"),
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(literal.Value)
			if err == nil {
				ip := parseIPLiteral(value)
				if ip != nil && !isExempt(ip) {
					pass.Reportf(literal.Pos(), "hard-coded IP address; use configuration instead")
				}
			}
			return true
		})
	}
	return nil, nil //nolint:nilnil // analysis.Analyzer.Run conventionally returns (nil, nil)
}

func isExempt(ip net.IP) bool {
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.Equal(net.IPv4bcast) {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	for _, network := range documentationNetworks {
		if network.Contains(addr) {
			return true
		}
	}
	return false
}

func parseIPLiteral(value string) net.IP {
	if ip := net.ParseIP(value); ip != nil {
		return ip
	}
	host, port, err := net.SplitHostPort(value)
	if err != nil || strings.ContainsAny(port, "/?#") || strings.IndexFunc(port, unicode.IsSpace) >= 0 {
		return nil
	}
	return net.ParseIP(host)
}
