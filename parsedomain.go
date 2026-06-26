package whoisworld

import "strings"

// DomainParseResult is the outcome of parsing a hostname: the normalized
// hostname, the registrable domain, the TLD, and the matched TLD metadata.
type DomainParseResult struct {
	Hostname string
	Domain   string
	Tld      string
	TldData  TldData
}

// ParseDomain extracts the registrable domain from a hostname using the TLD
// database. It returns ok == false when the input has no usable TLD, resolves
// to a reserved second-level label, or fails hostname validation — mirroring the
// TypeScript parseDomain returning null. The returned Domain/Hostname are
// normalized (lower-cased, or Punycode-encoded for IDNs).
func ParseDomain(hostname string) (DomainParseResult, bool) {
	trimmed := strings.TrimSpace(hostname)
	parts := strings.Split(trimmed, ".")
	if len(parts) < 2 {
		return DomainParseResult{}, false
	}

	cache := Tlds()
	if cache == nil {
		return DomainParseResult{}, false
	}

	last1 := strings.ToLower(parts[len(parts)-1])
	last2 := strings.ToLower(parts[len(parts)-2] + "." + last1)

	tldData, ok := cache[last1]
	if !ok {
		return DomainParseResult{}, false
	}

	result := DomainParseResult{
		Hostname: trimmed,
		TldData:  tldData,
		Tld:      tldData.Tld,
		Domain:   last2,
	}

	sampleDomains := tldData.SampleDomains
	if sampleDomains == nil {
		return DomainParseResult{}, false
	}

	// Four-level domain (e.g. sub.test.net.uk) when the third-from-last label
	// forms a registered sub-TLD key.
	if len(parts) > 3 {
		last3 := strings.ToLower(parts[len(parts)-3] + "." + last2)
		if _, ok := sampleDomains[last3]; ok {
			result.Domain = parts[len(parts)-4] + "." + parts[len(parts)-3] + "." + last2
			return finalize(result)
		}
	}

	// Three-level domain (e.g. test.co.uk) when the second-from-last label is a
	// registered sub-TLD key.
	if len(parts) > 2 {
		if _, ok := sampleDomains[last2]; ok {
			result.Domain = parts[len(parts)-3] + "." + last2
			return finalize(result)
		}
	}

	// A bare registered sub-TLD (e.g. "co.uk") cannot itself be a domain.
	if _, ok := sampleDomains[result.Domain]; ok {
		return DomainParseResult{}, false
	}

	return finalize(result)
}

// finalize runs the parsed result through sanitization, adopting the normalized
// domain/hostname, and reports whether it survived validation.
func finalize(result DomainParseResult) (DomainParseResult, bool) {
	domain, hostname, ok := sanitize(result.Domain, result.Hostname)
	if !ok {
		return DomainParseResult{}, false
	}
	result.Domain = domain
	result.Hostname = hostname
	return result, true
}
