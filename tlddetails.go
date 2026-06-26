package whoisworld

import "strings"

// TldDetails returns the metadata for a single TLD. The lookup trims surrounding
// whitespace and is case-insensitive. The second return value is false when the
// TLD is not present in the database.
func TldDetails(tld string) (TldData, bool) {
	key := strings.ToLower(strings.TrimSpace(tld))
	data, ok := Tlds()[key]
	return data, ok
}
