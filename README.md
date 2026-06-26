# whoisserver-world — Go version

Go library with parsed data to support WHOIS operations. It contains information
about every TLD available (WHOIS/RDAP servers, sample domains, IDN metadata), and
parses hostnames into their registrable domain and TLD. The TLD database is
embedded into the binary, so the library is self-contained and needs no runtime
file access.

This is a faithful port of the npm package
[`whoisserver-world`](https://github.com/7c/whoisserver-world); it keeps the same
parsing behavior, including internationalized domain name (IDN/Punycode)
handling. The bundled `whoisservers.json` is updated bi-annually from IANA.

> 📖 **[Full TLD overview & stats → docs/overview.md](docs/overview.md)** — every TLD with its WHOIS/RDAP servers, registry, IDN flag, sample domains and dates.

## Install

```bash
go get github.com/7c/whoisserver-world-go
```

## Usage

Use the `Domainname` type whenever you need a safe, sanitized view of a hostname.
It wraps the lower-level helpers, normalizes casing, applies IDN rules, and gives
you a single place to inspect the parsed result.

```go
package main

import (
	"fmt"

	whoisworld "github.com/7c/whoisserver-world-go"
)

func main() {
	d, err := whoisworld.NewDomainname("Foo.CM.GOV.NC.TR")
	if err != nil {
		panic(err)
	}
	fmt.Println(d.Hostname()) // "foo.cm.gov.nc.tr"
	fmt.Println(d.Domain())   // "cm.gov.nc.tr"
	fmt.Println(d.Tld())      // "tr"

	if whoisworld.IsValid("mañana.com") {
		u, _ := whoisworld.NewDomainname("mañana.com")
		fmt.Println(u.Domain()) // "xn--maana-pta.com"
	}

	// Raw access is still available if you need it:
	_ = whoisworld.Tlds()              // map of all known TLDs
	data, ok := whoisworld.TldDetails("com")
	if ok {
		fmt.Println(data.WhoisServer) // [whois.verisign-grs.com]
	}
	res, ok := whoisworld.ParseDomain("sub.test.com")
	if ok {
		fmt.Println(res.Domain) // "test.com"
	}
}
```

Have a `*url.URL`? Pass its `Hostname()` to `NewDomainname`.

## API

| Function | Description |
|----------|-------------|
| `ParseDomain(hostname string) (DomainParseResult, bool)` | Parse a hostname into its registrable domain and TLD. `ok == false` for invalid input. |
| `TldDetails(tld string) (TldData, bool)` | Metadata for a single TLD; trims and lower-cases the key. |
| `Tlds() TldMap` | The full, lazily-loaded TLD database (`map[string]TldData`). Treat as read-only. |
| `NewDomainname(hostname string) (*Domainname, error)` | Parse + validate; errors on invalid input. |
| `IsValid(hostname string) bool` | Whether a hostname parses to a valid domain. |

`Domainname` exposes `Hostname()`, `Domain()`, and `Tld()`.

## Behavior notes

- **parseDomain** turns hostnames into domains and TLDs without a PSL parser.
  It accepts ASCII/Punycode hostnames, and unicode input is normalized via
  Punycode `ToASCII`. As with the original library, unicode input is lower-cased
  with a non-locale-aware lower-casing — prefer already-lower-cased or Punycode
  (`xn--`) input.
- **RDAP support** — TLDs with RDAP expose a populated `RdapServers`.
- **IDN support** — IDN TLDs have `IsIDN == true`.
- **sampleDomains** — real, currently-registered example domains per TLD, used to
  verify WHOIS servers. They are sampled from the internet and may change on every
  data refresh; do not rely on specific values.
- **Sentinel values** — in the source data some numeric fields and `registry` may
  be the JSON literal `false` to mean "unknown"; these decode to `0` / `""`.

## Testing

```bash
go test ./...
```

The suite mirrors the TypeScript Jest tests and reuses the same fixtures under
`testdata/` (valid/invalid IDN sets, large invalid-hostname set), so a green run
means behavior matches the original.

## Example structure

```json
{
  "com": {
    "tld": "com",
    "tldUpdated": 1565740800000,
    "tldCreated": 473385600000,
    "whoisServer": ["whois.verisign-grs.com"],
    "registry": "http://www.verisigninc.com",
    "ianaUrl": "https://www.iana.org/domains/root/db/com.html",
    "t": 1672688512597,
    "version": 1,
    "sampleDomains": { "com": ["nic.com"] },
    "type": "generic",
    "isIDN": false,
    "rdapServers": ["https://rdap.verisign.com/com/v1/domain/"],
    "rdapUpdated": 1658865599106
  }
}
```
