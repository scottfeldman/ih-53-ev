package web

import _ "embed"

//go:embed htmx.min.js
var htmxMinJS string

//go:embed sse.js
var sseJS string
