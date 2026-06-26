package whoisworld

import (
	"strings"
	"testing"
)

func TestTldDetailsUnknown(t *testing.T) {
	if _, ok := TldDetails("notexisting"); ok {
		t.Error("TldDetails(\"notexisting\") = found, want not found")
	}
}

func TestTldDetailsStructureAndLookupNormalization(t *testing.T) {
	for tld := range Tlds() {
		// Look up with surrounding space and upper case to exercise normalization.
		data, ok := TldDetails(" " + strings.ToUpper(tld))
		if !ok {
			t.Errorf("TldDetails(%q) = not found", " "+strings.ToUpper(tld))
			continue
		}
		if data.Tld != tld {
			t.Errorf("entry %q: Tld = %q", tld, data.Tld)
		}
		// 0 is the decoded "unknown" (false) sentinel; otherwise plausible.
		if data.TldUpdated != 0 && data.TldUpdated <= 150000000000 {
			t.Errorf("entry %q: TldUpdated = %d", tld, data.TldUpdated)
		}
		if data.TldCreated != 0 && data.TldCreated <= 1 {
			t.Errorf("entry %q: TldCreated = %d", tld, data.TldCreated)
		}
		if data.IanaURL == "" || !strings.Contains(data.IanaURL, tld) {
			t.Errorf("entry %q: IanaURL = %q does not contain tld", tld, data.IanaURL)
		}
		if data.T <= 1500000000000 {
			t.Errorf("entry %q: T = %d", tld, data.T)
		}
		if data.Version <= 0 {
			t.Errorf("entry %q: Version = %d", tld, data.Version)
		}
		if data.SampleDomains == nil {
			t.Errorf("entry %q: SampleDomains is nil", tld)
		}
	}
}
