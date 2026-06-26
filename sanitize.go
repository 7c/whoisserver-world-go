package whoisworld

import (
	"regexp"
	"strings"
)

// Port of mybase's validHostname. The two regexes mirror the originals exactly;
// \A...\z anchor the whole string (no trailing-newline leniency).
var (
	validHostnameCharsRe = regexp.MustCompile(`\A[a-zA-Z0-9.-]{1,253}\.?\z`)
	validLabelCharsRe    = regexp.MustCompile(`\A[a-zA-Z0-9-]+\z`)
)

// validHostname reports whether value is a syntactically valid hostname, using
// the same rules as mybase.validHostname: an overall character/length check,
// then per-label checks (allowed chars, length < 64, no leading/trailing '-').
func validHostname(value string) bool {
	v := value
	if !validHostnameCharsRe.MatchString(v) {
		return false
	}
	if strings.HasSuffix(v, ".") {
		v = v[:len(v)-1]
	}
	if len(v) > 253 {
		return false
	}
	for _, label := range strings.Split(v, ".") {
		if !validLabelCharsRe.MatchString(label) ||
			len(label) >= 64 ||
			strings.HasPrefix(label, "-") ||
			strings.HasSuffix(label, "-") {
			return false
		}
	}
	return true
}

// hasUnicodePart reports whether domain changes when round-tripped through
// Punycode ToASCII — i.e. it contains a non-ASCII (unicode) label.
func hasUnicodePart(domain string) bool {
	ascii, err := punycodeToASCII(domain)
	if err != nil {
		return false
	}
	return ascii != domain
}

// sanitize normalizes and validates a parsed (domain, hostname) pair, returning
// the normalized values and whether they are acceptable. It mirrors mybase-
// backed sanitizedReturn: unicode domains are encoded to Punycode (hostname left
// as-is), otherwise both are lower-cased; the domain must be a valid hostname;
// and any xn-- domain must decode cleanly back to unicode.
func sanitize(domain, hostname string) (string, string, bool) {
	if hasUnicodePart(domain) {
		ascii, err := punycodeToASCII(domain)
		if err != nil {
			return "", "", false
		}
		domain = ascii
	} else {
		domain = strings.ToLower(domain)
		hostname = strings.ToLower(hostname)
	}

	if !validHostname(domain) {
		return "", "", false
	}

	if strings.HasPrefix(domain, "xn--") {
		if _, err := punycodeToUnicode(domain); err != nil {
			return "", "", false
		}
	}

	return domain, hostname, true
}
