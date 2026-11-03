package scaffold

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

type Data struct {
	Title, Author, Date string
	ShowCover, ShowTOC  bool
	TOCDepth            int
}

func Default() Data {
	return Data{Title: "Document Title", Author: "Your Name", Date: "2026-01-01",
		ShowCover: true, ShowTOC: true, TOCDepth: 2}
}

var tmpl = template.Must(template.New("md").Parse(
`---
title: "{{.Title}}"
author: "{{.Author}}"
date: "{{.Date}}"
show-cover: {{.ShowCover}}
show-toc: {{.ShowTOC}}
toc-depth: {{.TOCDepth}}
# confidentiality: false       # uncomment to disable the footer notice
# bibliography: refs.bib       # .bib file (relative to this .md) → footnote citations
# letterhead:                  # cover-page letterhead column
#   name: "Your Org"
#   contact: "you@example.com"
#   logo: logo.png             # relative to this .md
#   logo-width: "80%"          # optional; length or % of the column (default 100%)
# signature:
#   name: "Your Name"
#   credentials: ["Title"]
# appendix: sources.txt        # text file → file-list appendix
---

# Introduction

Write your content in Markdown. Headings become sections; **bold**, *italic*,
lists, tables, and > quotes all work.

## A Subsection

More content.
`))

func Markdown(d Data) string {
	var sb strings.Builder
	_ = tmpl.Execute(&sb, d)
	return sb.String()
}

// Write refuses to overwrite an existing path.
func Write(path string, d Data) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("file already exists: %s", path)
	}
	return os.WriteFile(path, []byte(Markdown(d)), 0o644)
}
