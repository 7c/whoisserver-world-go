package whoisworld

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPunycodeKnownVectors(t *testing.T) {
	toASCII := map[string]string{
		"münchen.de":  "xn--mnchen-3ya.de",
		"bücher.com":  "xn--bcher-kva.com",
		"example.com": "example.com",
	}
	for in, want := range toASCII {
		got, err := punycodeToASCII(in)
		if err != nil {
			t.Errorf("punycodeToASCII(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("punycodeToASCII(%q) = %q, want %q", in, got, want)
		}
	}

	toUnicode := map[string]string{
		"xn--mnchen-3ya.de": "münchen.de",
		"xn--bcher-kva.com": "bücher.com",
	}
	for in, want := range toUnicode {
		got, err := punycodeToUnicode(in)
		if err != nil {
			t.Errorf("punycodeToUnicode(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("punycodeToUnicode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPunycodeMalformedDecodeErrors(t *testing.T) {
	// Triple-dash xn--- labels are not valid punycode and must error on decode.
	for _, in := range []string{"xn---p1ai", "xn---2ga"} {
		if _, err := punyDecode(in[4:]); err == nil {
			t.Errorf("punyDecode(%q) = nil error, want error", in[4:])
		}
	}
}

func TestPunycodeRoundTripValidIDN(t *testing.T) {
	raw, err := os.ReadFile("testdata/validIDNDomains.json")
	if err != nil {
		t.Fatalf("read validIDNDomains.json: %v", err)
	}
	var domains []string
	if err := json.Unmarshal(raw, &domains); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, ascii := range domains {
		unicode, err := punycodeToUnicode(ascii)
		if err != nil {
			t.Errorf("punycodeToUnicode(%q): %v", ascii, err)
			continue
		}
		back, err := punycodeToASCII(unicode)
		if err != nil {
			t.Errorf("punycodeToASCII(%q) [from %q]: %v", unicode, ascii, err)
			continue
		}
		if back != ascii {
			t.Errorf("round-trip mismatch: %q -> %q -> %q", ascii, unicode, back)
		}
	}
}
