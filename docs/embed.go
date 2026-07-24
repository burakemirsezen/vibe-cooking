package docs

import _ "embed"

//go:embed openapi.yaml
var openAPIYAML string

func OpenAPIYAML() string {
	return openAPIYAML
}
