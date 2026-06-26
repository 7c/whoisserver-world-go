package whoisworld

import (
	"testing"
	"time"
)

func TestTldsContainsCommonAndCrossChecksDetails(t *testing.T) {
	all := Tlds()
	if len(all) == 0 {
		t.Fatal("Tlds() returned an empty map")
	}
	for _, tld := range []string{"com", "net", "org"} {
		if _, ok := all[tld]; !ok {
			t.Errorf("Tlds() missing %q", tld)
		}
	}
	for tld := range all {
		details, ok := TldDetails(tld)
		if !ok {
			t.Errorf("TldDetails(%q) = not found", tld)
			continue
		}
		if details.Tld != tld {
			t.Errorf("TldDetails(%q).Tld = %q, want %q", tld, details.Tld, tld)
		}
	}
}

func TestTldsContentIsWellFormed(t *testing.T) {
	const minTimestamp = 173385600000
	now := time.Now().UnixMilli()
	for tld, data := range Tlds() {
		if data.Tld != tld {
			t.Errorf("entry %q: Tld = %q", tld, data.Tld)
		}
		// A 0 value is the decoded "unknown" (false) sentinel; non-zero
		// timestamps must be plausible.
		if data.TldUpdated != 0 && (data.TldUpdated <= minTimestamp || data.TldUpdated >= now) {
			t.Errorf("entry %q: TldUpdated %d out of range", tld, data.TldUpdated)
		}
		if data.TldCreated != 0 && (data.TldCreated <= minTimestamp || data.TldCreated >= now) {
			t.Errorf("entry %q: TldCreated %d out of range", tld, data.TldCreated)
		}
		if data.Version <= 0 {
			t.Errorf("entry %q: Version = %d", tld, data.Version)
		}
		if data.SampleDomains == nil {
			t.Errorf("entry %q: SampleDomains is nil", tld)
		}
		if data.Type == "" {
			t.Errorf("entry %q: Type is empty", tld)
		}
		if data.RdapUpdated != 0 && (data.RdapUpdated <= minTimestamp || data.RdapUpdated >= now) {
			t.Errorf("entry %q: RdapUpdated %d out of range", tld, data.RdapUpdated)
		}
		if data.IanaURL == "" {
			t.Errorf("entry %q: IanaURL is empty", tld)
		}
	}
}
