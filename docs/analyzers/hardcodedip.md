# hardcodedip

Reports hard-coded IPv4 or IPv6 string literals, including addresses with ports. Fixed addresses tie source code to a network and can disclose internal topology. The diagnostic is `hard-coded IP address; use configuration instead`.

**This analyzer is off by default.** Enable it with `hardcodedip.enabled`.

```go
// Bad
const dbAddr = "198.18.0.10:5432"
const apiAddr = "[fd00::10]:443"

// Good
dbAddr := os.Getenv("DB_ADDR")
```

Files ending in `_test.go` are skipped. The analyzer exempts loopback (`127.0.0.0/8`, `::1`), unspecified (`0.0.0.0`, `::`), broadcast (`255.255.255.255`), and documentation addresses (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32`). IPv4-mapped IPv6 addresses inherit the IPv4 exemptions.

Each string literal is checked individually, without resolving concatenations or constants. Addresses inside URLs, CIDRs, surrounding text, or IPv6 zone identifiers are not extracted. When an address has a port suffix, the host is checked without validating the port; service names and empty or out-of-range ports are included, but a literal whose suffix contains whitespace, `/`, `?`, or `#` is not reported. Bare IPv6 addresses are parsed before host-port pairs.

Some object identifier (OID) strings, such as `2.5.4.3`, are also valid IPv4 addresses and can be reported even when they do not represent network addresses.

## Options

| Option | Default | Description |
|---|---|---|
| `enabled` | `false` | Turns the analyzer on. |

```yaml
linters:
  settings:
    custom:
      tidygo:
        type: "module"
        settings:
          hardcodedip:
            enabled: true
```
