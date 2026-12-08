package example

var ipv4 = "198.18.0.10:5432" // want `hard-coded IP address; use configuration instead`
var ipv6 = "[fd00::10]:443"   // want `hard-coded IP address; use configuration instead`
var invalid = "1.2.3"

var exempt = []string{
	"127.0.0.0", "127.255.255.255", "::1", "0.0.0.0", "::", "255.255.255.255",
	"192.0.2.0", "192.0.2.255", "198.51.100.0", "198.51.100.255",
	"203.0.113.0", "203.0.113.255", "2001:db8::", "2001:db8:ffff:ffff:ffff:ffff:ffff:ffff",
	"127.2.3.4:80", "[2001:db8::1]:443", "::ffff:127.0.0.1", "::ffff:0.0.0.0",
	"::ffff:255.255.255.255", "::ffff:192.0.2.1", "[::ffff:192.0.2.1]:443",
}

var neighboring = []string{
	"192.0.1.255",              // want `hard-coded IP address`
	"192.0.3.0",                // want `hard-coded IP address`
	"198.51.99.255",            // want `hard-coded IP address`
	"198.51.101.0",             // want `hard-coded IP address`
	"203.0.112.255",            // want `hard-coded IP address`
	"203.0.114.0",              // want `hard-coded IP address`
	"2001:db7:ffff::1",         // want `hard-coded IP address`
	"2001:db9::1",              // want `hard-coded IP address`
	"126.255.255.255",          // want `hard-coded IP address`
	"128.0.0.0",                // want `hard-coded IP address`
	"::ffff:198.18.0.10",       // want `hard-coded IP address`
	"[::ffff:198.18.0.10]:443", // want `hard-coded IP address`
}

var moreIPs = []string{
	"198.18.0.10",       // want `hard-coded IP address`
	"fd00::10",          // want `hard-coded IP address`
	"10.0.0.1",          // want `hard-coded IP address`
	"169.254.2.3",       // want `hard-coded IP address`
	"ff02::1",           // want `hard-coded IP address`
	`198.18.0.12`,       // want `hard-coded IP address`
	"198.18.0.\x31\x33", // want `hard-coded IP address`
	"[198.18.0.10]:80",  // want `hard-coded IP address`
	"fd00::1:443",       // want `hard-coded IP address`
	"198.18.0.10:80",    // want `hard-coded IP address`
	"198.18.0.10:",      // want `hard-coded IP address`
	"198.18.0.10:http",  // want `hard-coded IP address`
	"198.18.0.10:-1",    // want `hard-coded IP address`
	"198.18.0.10:99999", // want `hard-coded IP address`
}

var otherStrings = []string{
	"[fd00::1", "[fd00::1]", "999.2.3.4", "fe80::1%en0", "[fe80::1%en0]:80",
	"https://198.18.0.10", "198.18.0.0/16", "example.com:80", " 198.18.0.10", "198.18.0.10 ", "",
	"198.18." + "0.10",
	"198.18.0.10:80 is unreachable", "198.18.0.10: connection refused", "198.18.0.10:8080/api/v1",
	"198.18.0.10:80?query", "198.18.0.10:80#fragment", "198.18.0.10:80\tfailed", "[fd00::10]:80/path",
}

//line virtual_test.go:1
var virtualTestName = "198.18.0.11" // want `hard-coded IP address`
