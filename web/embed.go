package webassets

import "embed"

// FaviconSVG is served directly by the Go frontend handler and is also copied
// into Vite's production bundle from web/public.
//
//go:embed public/favicon.svg
var FaviconSVG []byte

// Files contains the production Vite bundle. The tracked placeholder keeps Go
// builds valid before Vite produces the deployable assets.
//
//go:embed dist
var Files embed.FS
