# mdtypst Template Guide

Complete guide to using templates with mdtypst for converting Markdown to Typst.

## Quick Start

### Basic Usage (Default Template)
```bash
mdtypst compile document.md                 # Convert to .typ only
mdtypst compile document.md output.pdf      # Convert and compile to PDF
mdtypst watch document.md output.pdf        # Watch and auto-compile
```

### With Custom Template
```bash
mdtypst compile document.md output.pdf -t @local/mypackage/template.typ  # Package
mdtypst compile document.md output.pdf -t ./custom.typ                    # Local file
mdtypst watch document.md output.pdf -t ~/templates/custom.typ            # Watch with template
```

## Template Specification

mdtypst supports **three ways** to specify templates, providing maximum flexibility for different use cases.

### 1. Package Notation (Recommended for Typst Packages)

Use Typst packages installed locally or from the preview registry:

```yaml
---
template: @local/mypackage/template.typ              # Latest version
template: @local/mypackage:1.0.0/template.typ        # Specific version
template: @preview/cool-report:2.1.0/template.typ    # Preview package
---
```

**Benefits:**
- Templates distributed with their Typst packages
- Version control built-in
- Works from any directory
- Updates sync with package versions

**Example workflow:**
```bash
# Install a Typst package with Pandoc template support
# (Package installation varies by package)

# Use it from anywhere
cd ~/projects/report-2025/
vim report.md
# Add: template: @local/mypackage/template.typ
mdtypst watch report.md report.pdf
```

### 2. Path Notation (For Custom Templates)

Specify template files using paths:

```yaml
---
template: ./my-template.typ           # Relative to markdown file
template: ~/templates/academic.typ    # Home directory
template: /abs/path/to/template.typ   # Absolute path
---
```

**Benefits:**
- Quick prototyping
- Project-specific customization
- No package installation needed

**Example workflow:**
```bash
project/
├── templates/
│   └── custom.typ
├── report.md              # template: ./templates/custom.typ
└── output/
```

### 3. Default Template (No Specification)

When no template is specified, mdtypst uses its bundled default template:

```yaml
---
title: "My Document"
# No template field - uses default
---
```

**Benefits:**
- Works out of the box
- No setup required
- Clean, professional styling
- No external dependencies

## Template Resolution Priority

Templates are resolved in this order (highest to lowest):

1. **Command-line flag**: `mdtypst compile doc.md out.pdf -t template.typ`
2. **Markdown metadata**: `template:` field in YAML frontmatter
3. **Config file**: `~/.config/mdtypst/config.toml`
4. **Bundled default**: mdtypst's included `template.typ`

**Example:**
```bash
# Config file has: template = "~/templates/default.typ"
# Markdown has: template: ./custom.typ
# Command uses: mdtypst compile doc.md out.pdf -t @local/mypackage/template.typ

# Result: Uses @local/mypackage/template.typ (command-line wins)
```

## Understanding Templates

### What is a Typst Template?

A Typst template is a `.typ` file that defines document layout and styling. Templates control:

- Page layout (margins, paper size, headers/footers)
- Typography (fonts, sizes, spacing, line height)
- Heading styles and hierarchy
- Code block appearance
- Links and references
- Title pages and front matter
- Table of contents formatting
- Custom elements (figures, tables, callouts)

### How Pandoc Uses Templates

The conversion pipeline works like this:

```
document.md (Markdown + YAML)
    ↓
Pandoc reads metadata and converts markdown to Typst syntax
    ↓
Template variables ($title$, $author$, etc.) replaced with YAML values
    ↓
Your content inserted at $body$ location
    ↓
document.typ (Complete Typst document)
    ↓
Typst compiles to PDF/HTML
```

## The Default Template

### Features

The bundled `template.typ` includes:

- ✅ Professional title page with author grid
- ✅ Custom header with title and page numbers (after page 1)
- ✅ Styled headings with proper hierarchy (6 levels)
- ✅ Syntax-highlighted code blocks with background
- ✅ Clickable links styled in blue
- ✅ Abstract section with styled background
- ✅ Automatic table of contents generation
- ✅ Justified text with optimized spacing
- ✅ Multi-column layout support
- ✅ Blockquote styling
- ✅ Definition list formatting

### Supported Metadata Variables

The default template recognizes these YAML fields:

```yaml
---
title: "Document Title"
author:
  - name: "Author Name"
    affiliation: "Institution"
    email: "email@example.com"
  - name: "Second Author"
    affiliation: "Another Institution"
    email: "author2@example.com"
date: "December 2025"
abstract: |
  Multi-line abstract text.
  Can span multiple lines.
toc: true                      # Generate table of contents
section-numbering: "1."        # Number sections (1., 1.1., etc.)
papersize: "us-letter"         # Paper size (a4, us-letter, etc.)
fontsize: 12pt                 # Base font size
mainfont: "Georgia"            # Font family
columns: 1                     # Number of columns (1 or 2)
lang: "en"                     # Language code
region: "US"                   # Region code
margin:                        # Custom margins
  x: 1.25in
  y: 1in
---
```

**Important:** Use **kebab-case** for variable names (e.g., `section-numbering`, not `sectionnumbering`) for consistency with Typst conventions.

## Complete Examples

### Example 1: Simple Document (Default Template)

**simple.md:**
```markdown
---
title: "Weekly Report"
author: "Your Name"
date: "December 11, 2025"
---

# Summary

This week we completed three major milestones...

# Next Steps

- Review feedback
- Implement changes
- Schedule follow-up
```

**Run:**
```bash
mdtypst watch simple.md simple.pdf
# Watches for changes and auto-compiles to PDF with default styling
```

### Example 2: Academic Paper (Package Template)

**paper.md:**
```markdown
---
template: @local/academic/paper-template.typ
title: "Machine Learning for Climate Modeling"
author:
  - name: "Dr. Jane Smith"
    affiliation: "Climate Research Institute"
    email: "j.smith@climate.edu"
  - name: "Prof. John Doe"
    affiliation: "University of Science"
    email: "j.doe@uni.edu"
date: "December 2025"
abstract: |
  We present a novel approach to climate modeling using
  transformer-based neural networks...
toc: true
section-numbering: "1."
---

# Introduction

Climate change presents one of the most pressing challenges...
```

**Run:**
```bash
mdtypst watch paper.md paper.pdf
# Uses academic package template with citation support
```

### Example 3: Custom Styled Report

**report.md:**
```markdown
---
template: ./templates/company-report.typ
title: "Q4 2025 Financial Report"
date: "December 31, 2025"
columns: 2
papersize: "a4"
---

# Executive Summary

Revenue increased 15% year-over-year...

# Financial Highlights

## Revenue
...

## Expenses
...
```

**Run:**
```bash
mdtypst watch report.md report.pdf
# Watch and auto-compile to PDF
```

## Creating Custom Templates

### Template Structure

A Pandoc-compatible Typst template follows this pattern:

```typst
// 1. Define styling function
#let conf(
  title: none,
  authors: none,
  date: none,
  section-numbering: none,  // Use kebab-case!
  toc: false,
  doc,
) = {
  // Page setup
  set page(
    paper: "us-letter",
    margin: 1.25in,
    numbering: "1",
  )

  // Text settings
  set text(
    font: "Georgia",
    size: 11pt,
  )

  // Heading numbering
  set heading(numbering: section-numbering)

  // Title page
  if title != none {
    align(center)[
      #text(size: 20pt, weight: "bold")[#title]
    ]
    v(2em)
  }

  // Table of contents
  if toc {
    outline(depth: 3, indent: true)
    pagebreak()
  }

  // Document body
  doc
}

// 2. Apply function with Pandoc variable substitution
#show: doc => conf(
$if(title)$
  title: [$title$],
$endif$
$if(author)$
  authors: (
$for(author)$
    ( name: [$author.name$],
      affiliation: [$author.affiliation$],
      email: "$author.email$" ),
$endfor$
  ),
$endif$
$if(date)$
  date: [$date$],
$endif$
$if(section-numbering)$
  section-numbering: "$section-numbering$",
$endif$
$if(toc)$
  toc: $toc$,
$endif$
  doc,
)

// 3. Helper definitions for Pandoc compatibility
#let blockquote(body) = [
  #set text(size: 0.92em)
  #block(inset: (left: 1.5em, top: 0.2em, bottom: 0.2em))[#body]
]

#let horizontalrule = [
  #line(start: (25%,0%), end: (75%,0%))
]

// 4. Body insertion point
$body$
```

### Pandoc Template Variables

Key variables Pandoc provides:

| Variable | Type | Description |
|----------|------|-------------|
| `$title$` | String | Document title |
| `$author$` | Array | Author(s) with nested fields |
| `$date$` | String | Date |
| `$abstract$` | String | Abstract text |
| `$body$` | Content | Converted markdown |
| `$if(var)$...$endif$` | Conditional | Conditional blocks |
| `$for(var)$...$endfor$` | Loop | Iterate over arrays |

### Distributing Templates as Packages

To make your template available via package notation:

1. **Create package structure:**
   ```
   ~/.local/share/typst/packages/local/mypackage/1.0.0/
   ├── typst.toml
   ├── template.typ           # Typst template
   ├── pandoc-template.typ    # Pandoc template
   └── README.md
   ```

2. **Create `typst.toml` manifest:**
   ```toml
   [package]
   name = "mypackage"
   version = "1.0.0"
   entrypoint = "template.typ"
   authors = ["Your Name"]
   description = "My custom Typst template with Pandoc support"
   ```

3. **Use from anywhere:**
   ```yaml
   template: @local/mypackage/pandoc-template.typ
   ```

## Configuration File

Create `~/.config/mdtypst/config.toml` to set defaults:

```toml
# Default template (any format: package, path, or commented for default)
template = "@local/mypackage/template.typ"
# OR
# template = "~/templates/default.typ"
# OR comment out to use bundled default

# HTML output in watch mode (true or false)
html_enabled = true
```

**Priority:** Command-line > Markdown metadata > Config file > Default

## Workflow Examples

### Workflow 1: Package-Based Templates

```bash
# One-time setup: Install package with template
# (Installation method varies by package)

# Use from anywhere
cd ~/documents/
vim report.md
# Add: template: @local/mypackage/template.typ

mdtypst watch report.md report.pdf
# Edit in one window, PDF updates automatically
```

### Workflow 2: Project-Specific Templates

```bash
project/
├── templates/
│   └── custom.typ
├── chapters/
│   ├── chapter1.md  # template: ../templates/custom.typ
│   └── chapter2.md  # template: ../templates/custom.typ
└── build/

cd chapters/
mdtypst watch chapter1.md ../build/chapter1.pdf
# Template relative path resolves correctly
```

### Workflow 3: Template Development

```bash
# Terminal 1: Watch document with template
mdtypst watch test.md test.pdf -t ./mytemplate.typ

# Terminal 2: Edit template
vim mytemplate.typ
# Save changes

# Terminal 3: Monitor for template changes and reconvert
while inotifywait -e modify mytemplate.typ; do
  echo "Template updated, reconverting..."
  mdtypst compile test.md test.pdf -t ./mytemplate.typ
done
```

### Workflow 4: Multi-Format Output

```bash
# Compile to PDF
mdtypst watch document.md document.pdf

# Compile to HTML
mdtypst watch document.md document.html

# Compile to PNG (first page)
mdtypst watch document.md document.png

# View outputs:
# - Typst handles compilation and live preview
# - Output format determined by file extension
```

## Common Customizations

### Change Margins

```typst
set page(
  margin: (x: 2cm, y: 2.5cm)  // Left/right: 2cm, Top/bottom: 2.5cm
)
```

### Change Font

```typst
set text(
  font: "Times New Roman",  // System font name
  size: 11pt,
  lang: "en",
)
```

### Custom Headers/Footers

```typst
set page(
  header: locate(loc => {
    if counter(page).at(loc).first() > 1 [
      #set text(size: 9pt, fill: gray)
      #smallcaps[Document Title]
      #h(1fr)
      Page #counter(page).display("1")
    ]
  }),
  footer: [
    #line(length: 100%)
    #align(center)[© 2025 Your Organization]
  ]
)
```

### Style Code Blocks

```typst
show raw.where(block: true): it => {
  block(
    fill: rgb("#f5f5f5"),
    inset: 10pt,
    radius: 4pt,
    width: 100%,
    it
  )
}

show raw.where(block: false): it => {
  box(
    fill: rgb("#f0f0f0"),
    inset: (x: 3pt, y: 0pt),
    outset: (y: 3pt),
    radius: 2pt,
    it
  )
}
```

### Style Headings

```typst
show heading.where(level: 1): it => {
  pagebreak(weak: true)
  block(
    width: 100%,
    inset: (bottom: 0.5em),
    {
      set text(size: 1.5em, weight: "bold")
      if section-numbering != none {
        counter(heading).display()
        h(0.5em)
      }
      it.body
    }
  )
  v(0.5em)
}
```

## Tips and Best Practices

### 1. Use Kebab-Case for Variables

Always use kebab-case in YAML frontmatter to match Typst conventions:

```yaml
# ✅ Correct
section-numbering: "1."
logo-path: "./assets/logo.png"
show-toc: true

# ❌ Avoid
sectionnumbering: "1."
logoPath: "./assets/logo.png"
showToc: true
```

### 2. Test Templates Before Distribution

```bash
# Create test document
echo '---
title: "Test"
---
# Heading
Test content' > test.md

# Test template
mdtypst compile test.md test.pdf -t ./mytemplate.typ

# Verify output exists
ls -lh test.pdf
```

### 3. Use Metadata Blocks

Always include YAML frontmatter for proper template variable substitution:

```markdown
---
title: "Required for most templates"
author: "Your Name"
date: "2025-12-11"
---
```

### 4. Embed Raw Typst for Custom Elements

For elements not supported by Markdown:

```markdown
\`\`\`{=typst}
#figure(
  rect(fill: blue.lighten(80%), width: 100%)[
    #align(center)[*Custom callout box*]
  ],
  caption: [Custom Typst element]
)
\`\`\`
```

### 5. Organize Templates by Type

```
~/.local/share/typst/packages/local/
├── academic/
│   └── 1.0.0/
│       ├── template.typ
│       └── pandoc-template.typ
├── business/
│   └── 1.0.0/
│       └── ...
└── personal/
    └── 1.0.0/
        └── ...
```

### 6. Version Control Templates

Keep templates in Git alongside documents:

```bash
git init
git add templates/ documents/
git commit -m "Initial project setup"
```

## Troubleshooting

### Template Not Found

**Error:** `Error: Template file not found: ...`

**Solutions:**
1. Check path is correct (relative to markdown file)
2. For packages, verify installation: `ls ~/.local/share/typst/packages/`
3. Use absolute path for testing: `template: /full/path/to/template.typ`

### Variables Not Replacing

**Problem:** See literal `$title$` in output

**Solutions:**
1. Ensure YAML frontmatter has proper syntax
2. Check quotes around string values
3. Verify template has `$if(title)$...$endif$` blocks

### Typst Compilation Errors

**Problem:** Generated `.typ` file has errors

**Solutions:**
1. Check template syntax: `typst compile template.typ test.pdf`
2. View generated file: `cat output.typ`
3. Look for mismatched braces or invalid Typst syntax

### Package Template Not Found

**Problem:** `Error: Typst package @local/mypackage not found`

**Solutions:**
1. Verify package installation location
2. Check package name matches directory name
3. Ensure version directory exists

## Resources

- [Typst Documentation](https://typst.app/docs/)
- [Typst Universe](https://typst.app/universe/) - Template gallery
- [Pandoc Templates Guide](https://pandoc.org/MANUAL.html#templates)
- [mdtypst Repository](https://github.com/yourusername/mdtypst)

## Next Steps

1. Try the bundled template: `mdtypst watch example.md example.pdf`
2. Customize the default template for your needs
3. Create specialized templates for different document types
4. Consider packaging your templates for easy distribution
5. Share your templates with the community!

---

**Happy writing with mdtypst!** 📝
