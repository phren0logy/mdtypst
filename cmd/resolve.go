package cmd

import (
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/config"
	"github.com/phren0logy/mdtypst/internal/frontmatter"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

// resolveTemplate applies priority: flag > frontmatter > config > default.
func resolveTemplate(flagVal, mdPath string) (templateref.Ref, error) {
	spec := flagVal
	if spec == "" {
		if v, err := frontmatter.Template(mdPath); err == nil && v != "" {
			spec = v
		} else if v, err := config.Template(); err == nil && v != "" {
			spec = v
		}
	}
	mdDir := filepath.Dir(mdPath)
	// Make a relative local-file spec absolute against the md dir before resolving.
	if spec != "" && !strings.HasPrefix(spec, "@") && !filepath.IsAbs(spec) {
		spec = filepath.Join(mdDir, spec)
	}
	return templateref.Resolve(spec, mdDir)
}
