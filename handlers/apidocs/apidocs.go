package apidocs

import (
	_ "embed"
	"encoding/json"
	"net/http"

	"go.laravel.com/web"
)

//go:embed openapi.json
var openAPISpec []byte

const scalarDocsHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Largo API Reference</title>
</head>
<body>
  <script id="api-reference" data-url="/api/openapi.json"></script>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>
`

func Spec(*web.Request) *web.Response {
	return web.JSON(json.RawMessage(openAPISpec)).WithStatus(http.StatusOK)
}

func Show(*web.Request) *web.Response {
	return web.HTML(scalarDocsHTML).WithStatus(http.StatusOK)
}
