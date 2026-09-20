// mdtypst shared library: typography constants, fonts, and report helpers.
// Typography follows Matthew Butterick's Practical Typography.

// ---- Colors ----
#let link-color = rgb("#0563C1")
#let header-gray = rgb("#808080")

// ---- Typography constants ----
#let margin-x = 1.5in
#let margin-top = 1in
#let margin-bottom = 1.25in
// Letterspacing applied wherever small caps are set.
//
// 0.08em is 8% OF THE EM, which is what puts it inside the 5–12% Butterick
// recommends for caps and small caps. That band is a fraction of the em, so the
// value satisfies it for any face whatsoever — changing the typeface cannot
// move a number expressed in em out of a band expressed in em, and the original
// choice therefore carries over to Source Sans 3 without needing a measurement
// to justify it.
//
// What a measurement CAN say is how loose 8% of the em looks against the width
// of the glyphs it separates, which does differ by face. MEASURED (typst 0.15.1
// (9dfd3a08), `measure()` on a 16-character string at 12.5pt): the mean
// small-cap advance is 0.502em in Source Sans 3 Semibold against 0.546em in
// Concourse OT 3 Semibold, the face this constant was first set against. So the
// same 0.08em is 15.9% of a glyph advance here where it was 14.7% there —
// marginally looser, by about a point of ratio.
//
// That is an observation, not a reason to retune. It is well under the
// difference between the ends of the recommended band, and a number tuned to a
// face this template no longer names would be worse than the general rule.
#let caps-tracking = 0.08em
// Applied to the footer, which is set in sentence case rather than small caps,
// so it is an ordinary mild loosening and not a caps-tracking decision.
#let footer-tracking = 0.03em
#let signature-line-thickness = 0.4pt

// ---- Fonts (primary first, then fallbacks) ----
//
// Every chain leads with a face that is present wherever `typst` is, so the
// default template renders the same document on a stock machine as on a
// fully-equipped one. That is the whole design rule here: a default that
// resolves to nothing on most machines is not a default.
//
// MEASURED (typst 0.15.1 (9dfd3a08), `typst fonts --ignore-system-fonts`):
// typst embeds Libertinus Serif, New Computer Modern, NCM Math and DejaVu Sans
// Mono — a serif, a serif, a math face and a monospace, and NO proportional
// sans at all. So the serif and monospace roles can lead with an embedded face
// and are satisfied everywhere; the two sans roles cannot, and lead with
// Source Sans 3 instead. mdtypst bundles Source Sans 3 under `fonts/` (OFL 1.1)
// so that the one family a user may have to install travels with the repo.
//
// Source Sans 3 rather than the system sans for a second reason: typst does not
// synthesize small caps, so a face without `smcp` renders `smallcaps()` as
// ordinary tracked-out lowercase, silently. This template sets six things in
// small caps, including the cover title. MEASURED, same typst, via `measure()`
// with and without `features: ("smcp",)`: Source Sans 3 Semibold changes set
// width (97.50pt -> 100.52pt) and so carries real small caps; Arial and
// Helvetica are not on this machine to measure and are named only as fallbacks.
//
// KNOWN LIMITATION. Source Sans 3's Italic and Semibold Italic have no `smcp`
// at all — the tag is absent from GSUB. A markdown heading containing emphasis
// therefore renders that one word as ordinary italic lowercase inside a line of
// small caps. Nothing else in this template touches sans italic.
#let body-font = ("Libertinus Serif", "Georgia", "Times New Roman")
#let heading-font = ("Source Sans 3", "Arial", "Helvetica")
// Same chain as the headings: the cover title differs by size and tracking, not
// by family. It stays a separate binding because a template that wants a
// display face for the title should have one place to put it.
#let title-font = ("Source Sans 3", "Arial", "Helvetica")
#let mono-font = ("DejaVu Sans Mono", "Courier New")

// ---- Signature block ----
#let signature-block(name: "", credentials: (), closing: "Sincerely,", signature-space: 0.6in) = {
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
// frontmatter key when present, so a document can label it "Appendix A: ..."
// and choose its own wording. The default is the bare word, because a default
// that names what the appendix CONTAINS is a house convention rather than a
// generic one. The heading carries a slugified label so a Markdown
// cross-reference, [Appendix A: ...](#appendix-a-...), resolves to it — the
// heading is emitted here rather than by cmarker, so cmarker cannot label it.
#let appendix(file-content, title: "Appendix", source: none) = {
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
