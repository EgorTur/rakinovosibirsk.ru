// Package docs exposes the API specification and documentation page.
package docs

import _ "embed"

//go:embed openapi.yaml
var OpenAPI []byte

//go:embed swagger.html
var SwaggerHTML []byte
