// Package whoisworld provides TLD lookup and registrable-domain parsing backed
// by an embedded, IANA-derived database (whoisservers.json) covering ~1300 TLDs
// with WHOIS/RDAP server endpoints, sample domains, and IDN metadata.
//
// It is a Go port of the npm package "whoisserver-world" and keeps the same
// parsing behavior, including internationalized domain name (IDN/Punycode)
// handling.
//
// Typical usage:
//
//	d, err := whoisworld.NewDomainname("Foo.CM.GOV.NC.TR")
//	if err != nil {
//	    // not a valid domain
//	}
//	d.Hostname() // "foo.cm.gov.nc.tr"
//	d.Domain()   // "cm.gov.nc.tr"
//	d.Tld()      // "tr"
//
//	data, ok := whoisworld.TldDetails("com")
//	if ok {
//	    _ = data.WhoisServer
//	}
package whoisworld
