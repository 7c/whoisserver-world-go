package whoisworld

import _ "embed"

// whoisServersJSON is the bundled TLD database, embedded into the binary so the
// library is self-contained and needs no runtime file access. It is the same
// whoisservers.json shipped by the TypeScript package.
//
//go:embed whoisservers.json
var whoisServersJSON []byte
