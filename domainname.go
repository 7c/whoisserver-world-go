package whoisworld

import "fmt"

// Domainname is a parsed, validated domain name. Construct it with
// NewDomainname; the zero value is not meaningful.
type Domainname struct {
	Data DomainParseResult
}

// NewDomainname parses and validates hostname, returning an error when it is not
// a valid domain name. Callers holding a *url.URL can pass its Hostname().
func NewDomainname(hostname string) (*Domainname, error) {
	res, ok := ParseDomain(hostname)
	if !ok {
		return nil, fmt.Errorf("invalid domain name: %s", hostname)
	}
	return &Domainname{Data: res}, nil
}

// IsValid reports whether hostname parses to a valid domain name.
func IsValid(hostname string) bool {
	_, ok := ParseDomain(hostname)
	return ok
}

// Hostname returns the normalized input hostname.
func (d *Domainname) Hostname() string { return d.Data.Hostname }

// Domain returns the registrable domain (e.g. "test.co.uk").
func (d *Domainname) Domain() string { return d.Data.Domain }

// Tld returns the top-level domain (e.g. "uk").
func (d *Domainname) Tld() string { return d.Data.Tld }
