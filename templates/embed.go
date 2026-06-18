package templates

import "embed"

//go:embed mdtypst.typ template.typ lib.typ typst.toml
var FS embed.FS
