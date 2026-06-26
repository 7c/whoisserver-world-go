package whoisworld

import (
	"encoding/json"
	"sync"
)

// TldMap maps a TLD key (lower-case, e.g. "com") to its metadata.
type TldMap map[string]TldData

// Registry is the registry URL for a TLD. In the source data this field is
// either a string or the JSON literal false; the false case decodes to "".
type Registry string

// UnmarshalJSON decodes a registry value, mapping JSON false/null to the empty
// string so the field is always a plain string in Go.
func (r *Registry) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "false", "null":
		*r = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*r = Registry(s)
	return nil
}

// TldData is the metadata stored for a single TLD. Timestamps are Unix epoch
// milliseconds. Field names mirror the keys in whoisservers.json.
//
// In the source data, numeric fields may carry the JSON literal false as a
// "value unknown" sentinel (the same convention as registry); those decode to 0.
type TldData struct {
	Tld           string              `json:"tld"`
	TldUpdated    int64               `json:"tldUpdated"`
	TldCreated    int64               `json:"tldCreated"`
	WhoisServer   []string            `json:"whoisServer"`
	Registry      Registry            `json:"registry"`
	Version       int                 `json:"version"`
	SampleDomains map[string][]string `json:"sampleDomains"`
	Type          string              `json:"type"`
	IsIDN         bool                `json:"isIDN"`
	RdapServers   []string            `json:"rdapServers"`
	RdapUpdated   int64               `json:"rdapUpdated"`
	IanaURL       string              `json:"ianaUrl"`
	T             int64               `json:"t"`
}

// falseInt is an int64 that also accepts the JSON literal false (or null),
// decoding it to 0 — mirroring the data's "false means unknown" convention.
type falseInt int64

func (f *falseInt) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "false", "null":
		*f = 0
		return nil
	}
	var n int64
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = falseInt(n)
	return nil
}

// UnmarshalJSON decodes a TldData, tolerating false-valued numeric fields.
func (d *TldData) UnmarshalJSON(b []byte) error {
	var a struct {
		Tld           string              `json:"tld"`
		TldUpdated    falseInt            `json:"tldUpdated"`
		TldCreated    falseInt            `json:"tldCreated"`
		WhoisServer   []string            `json:"whoisServer"`
		Registry      Registry            `json:"registry"`
		Version       int                 `json:"version"`
		SampleDomains map[string][]string `json:"sampleDomains"`
		Type          string              `json:"type"`
		IsIDN         bool                `json:"isIDN"`
		RdapServers   []string            `json:"rdapServers"`
		RdapUpdated   falseInt            `json:"rdapUpdated"`
		IanaURL       string              `json:"ianaUrl"`
		T             falseInt            `json:"t"`
	}
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*d = TldData{
		Tld:           a.Tld,
		TldUpdated:    int64(a.TldUpdated),
		TldCreated:    int64(a.TldCreated),
		WhoisServer:   a.WhoisServer,
		Registry:      a.Registry,
		Version:       a.Version,
		SampleDomains: a.SampleDomains,
		Type:          a.Type,
		IsIDN:         a.IsIDN,
		RdapServers:   a.RdapServers,
		RdapUpdated:   int64(a.RdapUpdated),
		IanaURL:       a.IanaURL,
		T:             int64(a.T),
	}
	return nil
}

var (
	tldsOnce  sync.Once
	tldsCache TldMap
)

// loadTlds parses the embedded database exactly once. On the (build-time
// impossible) event of a parse failure, the cache is left nil and callers see
// an empty map — mirroring the TypeScript tlds() returning false.
func loadTlds() {
	var m TldMap
	if err := json.Unmarshal(whoisServersJSON, &m); err == nil {
		tldsCache = m
	}
}

// Tlds returns the full TLD database as a shared, lazily-loaded map. The map is
// cached; callers must treat it as read-only.
func Tlds() TldMap {
	tldsOnce.Do(loadTlds)
	return tldsCache
}
