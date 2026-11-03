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

// ---- Fonts: one cascade, two tiers here, three in a house template ----
//
// Every chain runs system/stock-OS first, then the open-source floor. A house
// template that owns commercial licences puts its own families in front, which
// makes the full rule commercial -> system -> open source: best available
// typography on a well-equipped machine, a professional-looking fallback on an
// ordinary one, a guaranteed resolution everywhere. The generic template ships
// no commercial names, so its first tier is simply absent.
//
// This replaces 0.3.0's rule, "every chain leads with a face that is present
// wherever typst is". That rule is right about the END of a chain and wrong
// about its start: leading with the open-source floor hands it to the machines
// that had something better, which is nearly every professional machine. The
// floor is still there — it is just last, where it belongs.
//
// The tier-2 names are RESEARCHED rather than assumed, and the finding that
// shaped them is that Microsoft Office contributes nothing typst can use. On
// macOS, Office 2016 and later keep their fonts inside the application bundle;
// typst discovers fonts from the system directories and `--font-path` only, so
// it never sees them. On Windows, no Microsoft document states that Office
// installs its exclusive families (Garamond, Book Antiqua, Gill Sans MT, Aptos)
// into %SYSTEMROOT%\Fonts where a non-Office process would. So tier 2 is
// stock-OS, one macOS face and one Windows face per role, then the two faces
// both platforms carry:
//
//   serif  Palatino (macOS), Constantia (Windows), Georgia, Times New Roman
//   sans   Helvetica Neue (macOS), Segoe UI (Windows), Arial
//   mono   Menlo (macOS), Consolas (Windows), Courier New
//
// DOCUMENTED, per family: Microsoft Learn "Font List Windows 11" (updated
// 2022-06-16) and "Font List Windows 10" (updated 2024-03-18), main shipped
// tables; Apple HT211240 "Fonts included with macOS Big Sur" (published
// 2023-08-04), "installed and enabled automatically" section, still listed in
// Apple 122869 "Fonts included with macOS Tahoe" (published 2025-09-15). A
// family that could not be established from one of those is deliberately absent
// rather than forgotten: an entry that does not resolve makes a chain look
// deeper than it is.
//
// MEASURED (typst 0.15.1 (9dfd3a08), `typst fonts --ignore-system-fonts`):
// typst embeds Libertinus Serif, New Computer Modern, NCM Math and DejaVu Sans
// Mono — a serif, a serif, a math face and a monospace, and NO proportional
// sans at all. So the serif and monospace chains end in a face typst always
// has, and the sans chains end in Source Sans 3, which mdtypst bundles under
// `fonts/` (OFL 1.1) and installs where typst looks (internal/fontcache).
//
// KNOWN CONSEQUENCE. typst does not synthesize small caps, so a face without
// `smcp` renders `smallcaps()` as ordinary tracked-out lowercase, silently.
// MEASURED, same typst, via `measure()` with and without `features: ("smcp",)`:
// Source Sans 3 Semibold changes set width (97.50pt -> 100.52pt) and so carries
// real small caps. None of Helvetica Neue, Segoe UI or Arial is known to, and
// they now sit ABOVE it — so on a machine with a stock OS sans, a small-capped
// heading renders as tracked-out lowercase. That is what the cascade order
// costs, and the alternative costs every such machine its own typography.
//
// KNOWN LIMITATION. Source Sans 3's Italic and Semibold Italic have no `smcp`
// at all — the tag is absent from GSUB. A markdown heading containing emphasis
// therefore renders that one word as ordinary italic lowercase inside a line of
// small caps, whenever the sans chain has reached Source Sans 3. Nothing else
// in this template touches sans italic.
#let body-font = ("Palatino", "Constantia", "Georgia", "Times New Roman", "Libertinus Serif")
#let heading-font = ("Helvetica Neue", "Segoe UI", "Arial", "Source Sans 3")
// Same chain as the headings: the cover title differs by size and tracking, not
// by family. It stays a separate binding because a template that wants a
// display face for the title should have one place to put it.
#let title-font = ("Helvetica Neue", "Segoe UI", "Arial", "Source Sans 3")
#let mono-font = ("Menlo", "Consolas", "Courier New", "DejaVu Sans Mono")

// ---- Letterhead logo ----
//
// The width of the letterhead logo, from a letterhead dictionary's optional
// `logo-width`. Default 100% of the letterhead column, the width before the key
// existed, so a document that does not set it renders exactly as it did. The
// key exists because no single fixed width suits every image's proportions.
//
// Frontmatter YAML delivers a string, so "80%", "2.5in", "60mm" and the like are
// parsed here; a Typst length, ratio or relative length passes through, for a
// template calling this directly. Anything else is an error that names the key,
// rather than a logo quietly drawn at some other size.
#let logo-default-width = 100%
#let logo-width(lh) = {
  if type(lh) != dictionary or "logo-width" not in lh or lh.at("logo-width") == none {
    return logo-default-width
  }
  let w = lh.at("logo-width")
  if type(w) in (length, ratio, relative) { return w }
  assert(
    type(w) == str and w.trim().match(regex("^\d+(\.\d+)?(%|pt|mm|cm|in|em)$")) != none,
    message: "letterhead.logo-width must be a Typst length or percentage such as \"80%\" or \"2.5in\"; got " + repr(w),
  )
  eval(w.trim())
}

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
//
// font: the family, or fallback list of families, the file list is set in. Set
// from the document's `appendix-font` frontmatter key when present. The default
// is this package's `mono-font` chain. It is a parameter because the driver
// imports this helper from the bundled package whatever template is in play, so
// a house template's own monospace chain can never reach the file list; only a
// frontmatter key can.
#let appendix(file-content, title: "Appendix", source: none, font: mono-font) = {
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
        #set text(font: font, size: 8pt)
        #set list(indent: 1em)
        #for filename in file-lines {
          list[#insert-break-hints(filename)]
        }
      ]
    }
  }
}
