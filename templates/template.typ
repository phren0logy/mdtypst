#import "lib.typ": *

// Normalize an author value (string | array | none) to an array of strings.
#let _as-author-array(author) = {
  if author == none { () }
  else if type(author) == str { (author,) }
  else if type(author) == array { author.map(a => if type(a) == str { a } else { repr(a) }) }
  else { () }
}

// Plain text of a content tree. Used only by the introducing-paragraph
// heuristic in `template`, which needs to know whether a paragraph ends in a
// colon. Returns "" for anything it cannot walk, so an unrecognised node makes
// the heuristic decline rather than fail.
#let _plain(c) = {
  if type(c) == str { c }
  else if c == none { "" }
  else if type(c) != content { "" }
  else if c.has("text") { c.text }
  else if c.has("children") { c.children.map(_plain).join("") }
  else if c.has("body") { _plain(c.body) }
  else { "" }
}

#let _authors-inline(author) = _as-author-array(author).join(", ")
#let _first-author(author) = {
  let a = _as-author-array(author)
  if a.len() > 0 { a.first() } else { "" }
}

// A string (possibly multi-line) or array → array of lines.
#let _as-lines(v) = {
  if type(v) == array { v }
  else if type(v) == str { v.split("\n") }
  else { () }
}

#let _letterhead-column(lh) = [
  #if "logo" in lh and lh.at("logo") != none [
    // The CLI driver pre-builds the logo into an image (so a relative path
    // resolves relative to the .md), and applies `logo-width` there; this
    // branch never sees a string from the CLI. A bare string path is still
    // accepted for direct template use; it resolves relative to THIS file (so
    // in practice, a local copy of the template), and gets the same width.
    #{ let _logo = lh.at("logo"); if type(_logo) == str { image(_logo, width: logo-width(lh)) } else { _logo } }
    #v(0.5em)
  ]
  #text(size: 8pt)[
    #if "name" in lh [#text(weight: "bold")[#lh.at("name")] \ ]
    #if "contact" in lh [#for line in _as-lines(lh.at("contact")) [#line \ ]]
    #if "address" in lh [#v(0.4em) #for line in _as-lines(lh.at("address")) [#line \ ]]
  ]
]

#let _title-column(title, author, date, show-author, show-toc, toc-depth) = [
  // No explicit weight: a display face may carry its own, and forcing "bold"
  // could synthesize faux bold. Lining figures (caps context).
  // hyphenate: false — a hyphen-broken word in 24pt small caps reads as a typo,
  // not as justification; the title wraps on a word boundary instead.
  #text(font: title-font, size: 24pt, tracking: 0.05em, number-type: "lining",
        hyphenate: false)[
    #smallcaps(if title == none { "" } else { title })
  ]
  #v(0.8em)
  // `show-author: false` drops the Author row from the cover only — `author`
  // still sets the PDF document metadata and the running header.
  #grid(
    columns: (auto, 1fr), column-gutter: 1em, row-gutter: 0.3em,
    ..if show-author and author != none { (text(weight: "bold")[Author], [#_authors-inline(author)]) } else { () },
    ..if date != none { (text(weight: "bold")[Date], [#date]) } else { () },
  )
  #v(0.8em)
  #if show-toc [
    #text(font: heading-font, size: 13pt, weight: "semibold", tracking: caps-tracking, features: ("smcp",))[Contents]
    #v(0.3em)
    #outline(title: none, indent: auto, depth: toc-depth)
  ]
]

#let template(
  title: none,
  author: none,
  date: none,
  show-author: true,
  show-cover: false,
  // Butterick, "page break before": worth turning on for a long report where
  // each top-level heading is a major section; wrong for a letter, so it is
  // opt-in rather than a default.
  section-page-breaks: false,
  show-toc: false,
  toc-depth: none,
  confidentiality: none,
  letterhead: none,
  ..rest,
  body,
) = {
  set document(
    title: if title == none { "" } else { title },
    author: _as-author-array(author),
  )

  // Oldstyle figures in running text (Butterick); caps contexts override to lining.
  //
  // costs: widow and orphan prevention. Typst applies this by default; it is
  // stated explicitly so the intent survives a change of defaults, and so the
  // knob is visible. 100% is the default strength; 0% would disable it.
  // Butterick is deliberately undogmatic here ("try it, see how it looks"),
  // because suppressing widows leaves gaps at the foot of the page that can be
  // worse than the widow. Raise above 100% only if a specific page needs it.
  set text(font: body-font, size: 12pt, lang: "en", kerning: true, ligatures: true,
    number-type: "old-style", hyphenate: true,
    costs: (widow: 100%, orphan: 100%))
  set par(justify: false, leading: 0.6em, spacing: 1.0em)

  // No default notice. A generic template that stamped every page of every
  // document with a confidentiality legend would be asserting something about
  // documents it knows nothing about — and a legend that appears by default is
  // one nobody chose, which is exactly the kind a reader learns to ignore.
  // `confidentiality: "..."` opts in; `false` and the default are both silent.
  let conf-content = if confidentiality == false or confidentiality == none { none } else { [#confidentiality] }

  set page(
    paper: "us-letter",
    margin: (top: margin-top, bottom: margin-bottom, left: margin-x, right: margin-x),
    footer: if conf-content == none { none } else {
      place(center + horizon, text(size: 8pt, font: heading-font, tracking: footer-tracking, fill: header-gray, conf-content))
    },
    footer-descent: 0.5in,
  )

  // Heading blocks follow Butterick's page-breaking rules:
  //   sticky: true      "keep with next paragraph" — always use with headings,
  //                     so a heading never sits alone at the foot of a page.
  //   breakable: false  "keep lines together" — a heading that wraps to two
  //                     lines must not split across a page break. Applied to
  //                     headings only, never to body paragraphs: Butterick
  //                     warns it is a blunt tool that opens gaps in long text.
  set heading(numbering: none)
  // Heading gaps are set via block above/below rather than v() inside the
  // block: adjacent block spacing collapses to the larger value instead of
  // summing, so a level-2 heading directly under a level-1 heading sits at the
  // subordinate distance rather than at v(below) + inter-block gap + v(above).
  // above/below spacing is also weak, so it vanishes at the top of a page and
  // the old `if not section-page-breaks { v(1em) }` guard is unnecessary.
  show heading.where(level: 1): it => {
    // "page break before" — top-level sections start a new page in long
    // documents. weak: true collapses the break when one has just occurred
    // (after the cover, or at the document start), so no blank page appears.
    if section-page-breaks { pagebreak(weak: true) }
    block(sticky: true, breakable: false, above: 1.5em, below: 0.8em)[
      #text(font: heading-font, size: 12.5pt, weight: "semibold", tracking: caps-tracking, features: ("smcp",), number-type: "lining", it.body)
    ]
  }
  show heading.where(level: 2): it => block(sticky: true, breakable: false, above: 1em, below: 0.6em)[
    #text(font: heading-font, size: 12pt, weight: "regular", tracking: caps-tracking, features: ("smcp",), number-type: "lining", it.body)
  ]
  show heading.where(level: 3): it => block(sticky: true)[
    #v(0.5em)
    #text(font: heading-font, size: 11pt, weight: "regular", number-type: "lining", it.body)
    #v(0.1em)
  ]

  // Butterick's "keep with next paragraph" has no counterpart that reaches
  // backwards: `sticky` binds a block to the one that follows it, so a block
  // quote can never bind itself to the paragraph introducing it, and a show
  // rule cannot look ahead to see what comes next.
  //
  // Heuristic: a paragraph ending in a colon is introducing whatever follows —
  // a quotation, a table, a list — so bind it forward. This is an extension in
  // the spirit of Butterick's rule rather than one of his rules. A paragraph
  // that ends in a colon without introducing anything is also made sticky;
  // the only consequence is that it cannot be the last block on a page.
  show par: it => {
    if _plain(it.body).trim().ends-with(":") { block(sticky: true, it) } else { it }
  }

  // Table rows hold together: cell content never splits across a page break,
  // so a row that does not fit moves wholly to the next page — Butterick's
  // "keep lines together", applied to tables. Typst has no conditional form
  // ("break only when N+ lines would carry over"), so this is unconditional;
  // the trade is that a single cell taller than a full page would overflow
  // rather than break, so keep any one cell shorter than a page.
  show table.cell: it => block(breakable: false, it)

  // Links. External URLs keep the accent color (the only cue a URL is clickable).
  // Internal references (e.g. a Markdown link to a heading, [text](#slug)) render
  // in the heading face's small caps + accent, with the target heading's page
  // auto-appended.
  show link: it => {
    if type(it.dest) == str {
      // External URL.
      text(fill: link-color, it)
    } else if type(it.dest) == label {
      // Markdown anchor link to a heading, [text](#slug). (TOC and footnote
      // links use location destinations, not labels, so they are untouched.)
      context {
        // Native kerning only — no added letterspacing on the reference.
        let ref = text(fill: link-color, font: heading-font,
          features: ("smcp",))[#smallcaps(it.body)]
        let els = query(it.dest)
        if els.len() > 0 {
          let p = counter(page).at(els.first().location()).first()
          [#ref (p.~#p)]
        } else { ref }
      }
    } else {
      it
    }
  }
  // Inline code and code blocks use the monospace face (not Typst's default).
  show raw: set text(font: mono-font)
  show quote: it => pad(left: 1.5em, right: 1.5em, block(
    stroke: (left: 0.5pt + black),
    inset: (left: 1em, rest: 0em),
    text(font: mono-font, size: 10pt, it.body),
  ))

  set bibliography(style: "chicago-notes")
  show bibliography: none

  if show-cover {
    if letterhead != none {
      grid(
        columns: (1.25in, 1fr), column-gutter: 0.4in,
        _letterhead-column(letterhead),
        _title-column(title, author, date, show-author, show-toc, toc-depth),
      )
    } else {
      _title-column(title, author, date, show-author, show-toc, toc-depth)
    }
    pagebreak()
  }

  // The running head identifies the document, so that a loose page is traceable
  // back to the right file. The first author is what it names: the title is
  // already at the top of the cover, and an author is the shorter line.
  let running-name = _first-author(author)

  set page(header: if not show-cover { none } else {
    context align(right)[
      #text(font: heading-font, fill: header-gray, size: 8pt, number-type: "lining")[
        #running-name \
        #if date != none [#date \ ]
        Page #counter(page).display() of #counter(page).final().first()
      ]
    ]
  }, header-ascent: 0.25in)

  body
}
