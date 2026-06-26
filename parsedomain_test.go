package whoisworld

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func mustParse(t *testing.T, hostname string) DomainParseResult {
	t.Helper()
	res, ok := ParseDomain(hostname)
	if !ok {
		t.Fatalf("ParseDomain(%q) = not found, want a result", hostname)
	}
	return res
}

func readStringArray(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	return out
}

func TestParseDomainInvalidInputs(t *testing.T) {
	// The TS suite also probes non-string args; in Go the signature already
	// forbids those, so the meaningful case is the empty string.
	if _, ok := ParseDomain(""); ok {
		t.Errorf("ParseDomain(%q) = found, want not found", "")
	}
}

func TestParseDomainBasics(t *testing.T) {
	cases := map[string]string{
		"sub.test.com":         "test.com",
		"test.com":             "test.com",
		"sub.sub.sub.test.com": "test.com",
		"sub.sub.subtest.com":  "subtest.com",
	}
	for in, want := range cases {
		if got := mustParse(t, in).Domain; got != want {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", in, got, want)
		}
	}
}

func TestParseDomainCcTldSampleSweep(t *testing.T) {
	seeds := []struct{ expectedTld, seed string }{
		{"tr", "nic.tr"},
		{"uk", "test.uk"},
		{"in", "test.in"},
		{"cc", "test.cc"},
	}
	for _, s := range seeds {
		sample := mustParse(t, s.seed).TldData.SampleDomains
		for _, domains := range sample {
			for _, domain := range domains {
				hostname := "sub." + strings.ToUpper(domain)
				res := mustParse(t, hostname)
				if res.TldData.Tld != s.expectedTld {
					t.Errorf("ParseDomain(%q).Tld = %q, want %q", hostname, res.TldData.Tld, s.expectedTld)
				}
				if res.Hostname != strings.ToLower(hostname) {
					t.Errorf("ParseDomain(%q).Hostname = %q, want %q", hostname, res.Hostname, strings.ToLower(hostname))
				}
				if res.Domain != strings.ToLower(domain) {
					t.Errorf("ParseDomain(%q).Domain = %q, want %q", hostname, res.Domain, strings.ToLower(domain))
				}
			}
		}
	}
}

func TestParseDomainSingleCases(t *testing.T) {
	cases := map[string]string{
		"test.uk":             "test.uk",
		"test2.test.uk":       "test.uk",
		"test3.test2.test.uk": "test.uk",
		"test.co.uk":          "test.co.uk",
		"test.net.uk":         "test.net.uk",
		"sub.test.net.uk":     "test.net.uk",
	}
	for in, want := range cases {
		if got := mustParse(t, in).Domain; got != want {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", in, got, want)
		}
	}
}

func TestParseDomainWhitespace(t *testing.T) {
	cases := map[string]string{
		" test.uk":               "test.uk",
		"  test2.test.uk":        "test.uk",
		"   test3.test2.test.uk": "test.uk",
		"    test.co.uk":         "test.co.uk",
		"     test.net.uk":       "test.net.uk",
		"      sub.test.net.uk":  "test.net.uk",
		"test.uk ":               "test.uk",
		"test2.test.uk  ":        "test.uk",
		"test3.test2.test.uk   ": "test.uk",
		"test.co.uk    ":         "test.co.uk",
		"test.net.uk     ":       "test.net.uk",
		"sub.test.net.uk      ":  "test.net.uk",
	}
	for in, want := range cases {
		if got := mustParse(t, in).Domain; got != want {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", in, got, want)
		}
	}
}

func TestParseDomainSubTldsCannotBeDomains(t *testing.T) {
	for _, in := range []string{"co.uk", "net.tr", "gov.tr"} {
		if _, ok := ParseDomain(in); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", in)
		}
	}

	sample := mustParse(t, "test.uk").TldData.SampleDomains
	for sltld := range sample {
		if _, ok := ParseDomain(sltld); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", sltld)
		}

		hostname := "domain1." + strings.ToUpper(sltld)
		if got := mustParse(t, hostname).Domain; got != strings.ToLower(hostname) {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", hostname, got, strings.ToLower(hostname))
		}

		hostname2 := "sub1.domain1." + strings.ToUpper(sltld)
		if got := mustParse(t, hostname2).Domain; got != strings.ToLower(hostname) {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", hostname2, got, strings.ToLower(hostname))
		}
	}
}

func TestParseDomainValidTldInvalidDomainPart(t *testing.T) {
	invalid := []string{
		`$test.in`,
		`"test.in`,
		`'test.in`,
		`static..gr"`,
		`\\\\"test.in`,
		`\test.in`,
		`test. in`,
		`test . in`,
		`test .gov.uk`,
		`test.gov .uk`,
		`test. gov .uk`,
	}
	for _, in := range invalid {
		if _, ok := ParseDomain(in); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", in)
		}
	}
}

func TestParseDomainHugeInvalidSet(t *testing.T) {
	raw, err := os.ReadFile("testdata/invalidHostnames.txt")
	if err != nil {
		t.Fatalf("read invalidHostnames.txt: %v", err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if _, ok := ParseDomain(line); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", line)
		}
	}
}

func TestParseDomainValidIDN(t *testing.T) {
	for _, domain := range readStringArray(t, "testdata/validIDNDomains.json") {
		if got := mustParse(t, domain).Domain; got != domain {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", domain, got, domain)
		}
	}

	cases := map[string]string{
		"xn-p1ai.com":             "xn-p1ai.com",
		"abc.xn-p1ai.com":         "xn-p1ai.com",
		"xn-80aa2ca.xn--p1ai.com": "xn--p1ai.com",
	}
	for in, want := range cases {
		if got := mustParse(t, in).Domain; got != want {
			t.Errorf("ParseDomain(%q).Domain = %q, want %q", in, got, want)
		}
	}
}

func TestParseDomainUnicodeInput(t *testing.T) {
	for _, domain := range readStringArray(t, "testdata/validIDNDomains.json") {
		unicodeDomain, err := punycodeToUnicode(domain)
		if err != nil {
			t.Fatalf("punycodeToUnicode(%q): %v", domain, err)
		}
		if _, ok := ParseDomain(unicodeDomain); !ok {
			t.Errorf("ParseDomain(%q) [from %q] = not found, want found", unicodeDomain, domain)
		}
	}
}

func TestParseDomainInvalidIDN(t *testing.T) {
	for _, domain := range readStringArray(t, "testdata/invalidIDNDomains.json") {
		if _, ok := ParseDomain(domain); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", domain)
		}
	}

	for _, in := range []string{
		"xn---p1ai.com",
		"sub.xn---p1ai.com",
		"sub.sub.xn---p1ai.com",
		"xn---p1ai.sub.xn---p1ai.com",
		"xn--p1ai.sub.xn---p1ai.com",
		"xn-p1ai.sub.xn---p1ai.com",
	} {
		if _, ok := ParseDomain(in); ok {
			t.Errorf("ParseDomain(%q) = found, want not found", in)
		}
	}
}
