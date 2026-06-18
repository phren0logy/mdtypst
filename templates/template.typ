#import "lib.typ": *

// Normalize an author value (string | array | none) to an array of strings.
#let _as-author-array(author) = {
  if author == none { () }
  else if type(author) == str { (author,) }
  else if type(author) == array { author.map(a => if type(a) == str { a } else { repr(a) }) }
  else { () }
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
    // resolves relative to the .md). A bare string path is still accepted for
    // direct template use, where it resolves relative to the calling .typ.
    #{ let _logo = lh.at("logo"); if type(_logo) == str { image(_logo, width: 100%) } else { _logo } }
    #v(0.5em)
  ]
  #text(size: 8pt)[
    #if "name" in lh [#text(weight: "bold")[#lh.at("name")] \ ]
    #if "contact" in lh [#for line in _as-lines(lh.at("contact")) [#line \ ]]
    #if "address" in lh [#v(0.4em) #for line in _as-lines(lh.at("address")) [#line \ ]]
    #if "services" in lh and lh.at("services") != none [
      #v(0.4em)
      #text(size: 7.5pt)[#for s in lh.at("services") [• #s \ ]]
    ]
  ]
]

#let _title-column(title, author, date, show-toc, toc-depth) = [
  // No explicit weight: the caps font (Concourse 6 Caps) carries its own weight;
  // forcing "bold" could synthesize faux bold. Lining figures (caps context).
  #text(font: title-font, size: 24pt, tracking: 0.05em, number-type: "lining")[
    #smallcaps(if title == none { "" } else { title })
  ]
  #v(0.8em)
  #grid(
    columns: (auto, 1fr), column-gutter: 1em, row-gutter: 0.3em,
    ..if author != none { (text(weight: "bold")[Author], [#_authors-inline(author)]) } else { () },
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
  show-cover: false,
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
  set text(font: body-font, size: 12pt, lang: "en", kerning: true, ligatures: true,
    number-type: "old-style")
  set par(justify: false, leading: 0.6em, spacing: 1.0em)

  let conf-content = if confidentiality == false { none } else if confidentiality == none { default-confidentiality } else { [#confidentiality] }

  set page(
    paper: "us-letter",
    margin: (top: margin-top, bottom: margin-bottom, left: margin-x, right: margin-x),
    footer: if conf-content == none { none } else {
      place(center + horizon, text(size: 8pt, font: heading-font, tracking: footer-tracking, fill: header-gray, conf-content))
    },
    footer-descent: 0.5in,
  )

  set heading(numbering: none)
  show heading.where(level: 1): it => block(sticky: true)[
    #v(1em)
    #text(font: heading-font, size: 12.5pt, weight: "semibold", tracking: caps-tracking, features: ("smcp",), number-type: "lining", it.body)
    #v(0.3em)
  ]
  show heading.where(level: 2): it => block(sticky: true)[
    #v(0.8em)
    #text(font: heading-font, size: 12pt, weight: "regular", tracking: caps-tracking, features: ("smcp",), number-type: "lining", it.body)
    #v(0.15em)
  ]
  show heading.where(level: 3): it => block(sticky: true)[
    #v(0.5em)
    #text(font: heading-font, size: 11pt, weight: "regular", number-type: "lining", it.body)
    #v(0.1em)
  ]

  // Links. External URLs keep the accent color (the only cue a URL is clickable).
  // Internal references (e.g. a Markdown link to a heading, [text](#slug)) render
  // in Concourse small caps + accent, with the target heading's page auto-appended.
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
        _title-column(title, author, date, show-toc, toc-depth),
      )
    } else {
      _title-column(title, author, date, show-toc, toc-depth)
    }
    pagebreak()
  }

  set page(header: if not show-cover { none } else {
    context pad(right: -0.5in)[
      #align(right)[
        #text(font: heading-font, fill: header-gray, size: 8pt, number-type: "lining")[
          #_first-author(author) \
          #if date != none [#date \ ]
          Page #counter(page).display() of #counter(page).final().first()
        ]
      ]
    ]
  }, header-ascent: 0.25in)

  body
}
