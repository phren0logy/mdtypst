// mdtypst shared library: typography constants, fonts, and report helpers.
// Typography follows Matthew Butterick's Practical Typography.

// ---- Colors ----
#let link-color = rgb("#0563C1")
#let header-gray = rgb("#808080")

// ---- Typography constants ----
#let margin-x = 1.5in
#let margin-top = 1in
#let margin-bottom = 1.25in
#let caps-tracking = 0.08em
#let footer-tracking = 0.03em
#let signature-line-thickness = 0.4pt

// ---- Fonts (primary first, then fallbacks) ----
//
// Source Sans 3 sits ahead of Arial in both sans chains because typst embeds no
// proportional sans at all — only DejaVu Sans Mono, Libertinus Serif and New
// Computer Modern — so a machine without Concourse and without the Microsoft
// core faces has nothing to fall through to but a serif. It is also the only
// entry in either sans chain with real small caps: typst does not synthesize
// them, so a face lacking `smcp` renders `smallcaps()` as ordinary tracked-out
// lowercase, silently. Six of this template's roles apply small caps, including
// the cover title, and neither Arial nor `Concourse 6 Caps` carries `smcp`.
//
// KNOWN LIMITATION. Source Sans 3's Italic and Semibold Italic have no `smcp`
// at all — the tag is absent from GSUB. A markdown heading containing emphasis
// therefore renders that one word as ordinary italic lowercase inside a line of
// small caps, whenever the sans chain has fallen through to Source Sans 3.
// Nothing else in this template touches sans italic.
#let body-font = ("Equity OT A", "Equity A", "Georgia", "Times New Roman")
#let heading-font = ("Concourse OT 3", "Concourse 3", "Source Sans 3", "Arial")
// Caps font first so the cover title gets REAL small caps (Concourse OT 6 has
// no smcp). smallcaps()/smcp is still applied so the OT-weight fallbacks also
// render as small caps.
#let title-font = ("Concourse 6 Caps", "Concourse OT 4", "Concourse 4", "Source Sans 3", "Arial")
#let mono-font = ("Triplicate OT B", "Triplicate B", "Courier New")

// ---- Default confidentiality footer text (generic) ----
#let default-confidentiality = [
  CONFIDENTIAL: This document contains confidential information. Further disclosure
  is prohibited without specific consent or as otherwise legally permissible.
]

// ---- Signature block ----
#let signature-block(name: "", credentials: (), closing: "Respectfully Submitted,", signature-space: 0.6in) = {
  // The spacer sits outside the unbreakable block so that only the closing,
  // the wet-signature gap, and the name lines must fit on the page — keeping
  // the signature attached to the closing text instead of jumping to a fresh
  // page. `signature-space` leaves room for the
  // handwritten signature above the rule; `closing` and the gap are overridable
  // from the frontmatter's signature mapping.
  v(2em, weak: true)
  block(breakable: false)[
    #closing
    #v(signature-space)
    #line(length: 2.5in, stroke: signature-line-thickness)
    #name \
    #for credential in credentials {
      [#credential \ ]
    }
  ]
}

// ---- Filename break hints (underscores, hyphens, camelCase, acronyms) ----
#let insert-break-hints(text) = {
  let is-uppercase(char) = { char == upper(char) and char != lower(char) }
  let is-lowercase(char) = { char == lower(char) and char != upper(char) }

  let after-delimiters = text
    .replace("_", "_\u{200B}")
    .replace("-", "-\u{200B}")

  let chars = after-delimiters.codepoints()
  let result = ""
  for i in range(chars.len()) {
    let current = chars.at(i)
    result += current
    if i < chars.len() - 1 {
      let next = chars.at(i + 1)
      if is-lowercase(current) and is-uppercase(next) {
        result += "\u{200B}"
      }
      if is-uppercase(current) and is-uppercase(next) {
        if i < chars.len() - 2 {
          let char-after-next = chars.at(i + 2)
          if is-lowercase(char-after-next) { result += "\u{200B}" }
        }
      }
    }
  }
  result
}

// ---- Appendix: file list in three columns ----
// file-content must be an already-read string (caller does read() in the driver,
// so the path resolves relative to the .md, not relative to this lib file).
// source: optional path string shown in error messages for easier debugging.
// GitHub-style heading slug, matching what cmarker generates for Markdown
// headings: lowercased, spaces to hyphens, every other non-alphanumeric
// dropped. A dropped character between two spaces therefore leaves "--",
// exactly as cmarker does it.
#let _slugify(s) = {
  let out = ""
  for c in lower(s).clusters() {
    if c.match(regex("^[a-z0-9]$")) != none { out += c }
    else if c == " " or c == "-" { out += "-" }
  }
  out
}

// title: the full appendix heading. Set from the document's `appendix-title`
// frontmatter key when present, so a report can label it "Appendix A: ..." and
// choose its own wording. The heading carries a slugified label so a Markdown
// cross-reference, [Appendix A: ...](#appendix-a-...), resolves to it — the
// heading is emitted here rather than by cmarker, so cmarker cannot label it.
#let appendix(file-content, title: "Appendix: Sources of Information", source: none) = {
  let subtitle = title
  if type(file-content) != str or file-content.trim() == "" {
    heading(level: 1)[#subtitle]
    if source != none {
      text(fill: red)[Error: appendix file is empty: #source]
    } else {
      text(fill: red)[Error: appendix file is empty]
    }
  } else {
    let file-lines = file-content.split("\n").filter(line => line.trim() != "")
    if file-lines.len() == 0 {
      heading(level: 1)[#subtitle]
      if source != none {
        text(fill: red)[Error: appendix file is empty: #source]
      } else {
        text(fill: red)[Error: appendix file is empty]
      }
    } else {
      pagebreak()
      [#heading(level: 1)[#subtitle] #label(_slugify(subtitle))]
      columns(3, gutter: 1em)[
        #set text(font: mono-font, size: 8pt)
        #set list(indent: 1em)
        #for filename in file-lines {
          list[#insert-break-hints(filename)]
        }
      ]
    }
  }
}
