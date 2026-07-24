package webassets

import "embed"

// Files contains the production Vite bundle. The tracked placeholder keeps Go
// builds valid before Vite produces the deployable assets.
//
//go:embed dist
var Files embed.FS
