// Custom Typst Template for Pandoc
// This template provides a clean, professional document layout

#let conf(
  title: none,
  authors: none,
  date: none,
  abstract: none,
  cols: 1,
  margin: (x: 1.25in, y: 1.25in),
  paper: "us-letter",
  lang: "en",
  region: "US",
  font: (),
  fontsize: 11pt,
  section-numbering: none,
  toc: false,
  doc,
) = {
  // Page setup
  set page(
    paper: paper,
    margin: margin,
    numbering: "1",
    header: context {
      if counter(page).get().first() > 1 [
        #set text(size: 9pt, fill: gray)
        #smallcaps[#title]
        #h(1fr)
        #counter(page).display("1")
      ]
    },
  )

  // Paragraph settings
  set par(justify: true, leading: 0.65em)

  // Text settings
  if font.len() > 0 {
    set text(
      lang: lang,
      region: region,
      font: font,
      size: fontsize,
    )
  } else {
    set text(
      lang: lang,
      region: region,
      size: fontsize,
    )
  }

  // Heading settings
  set heading(numbering: section-numbering)
  
  show heading.where(level: 1): it => {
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

  show heading.where(level: 2): it => {
    block(
      width: 100%,
      inset: (top: 0.5em, bottom: 0.3em),
      {
        set text(size: 1.2em, weight: "bold")
        if section-numbering != none {
          counter(heading).display()
          h(0.5em)
        }
        it.body
      }
    )
  }
  
  // Link styling
  show link: it => {
    set text(fill: rgb("#0066cc"))
    underline(it)
  }
  
  // Code block styling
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
  
  // Title page
  if title != none {
    align(center)[
      #v(2em)
      #block(
        width: 80%,
        text(weight: "bold", size: 2em)[#title]
      )
      #v(1em)
    ]
  }
  
  // Authors
  if authors != none {
    let count = authors.len()
    let ncols = calc.min(count, 3)
    align(center)[
      #grid(
        columns: (1fr,) * ncols,
        row-gutter: 1em,
        ..authors.map(author =>
          [
            #text(size: 1.1em)[#author.name] \
            #text(size: 0.9em, style: "italic")[#author.affiliation] \
            #text(size: 0.9em)[#link("mailto:" + author.email)]
          ]
        )
      )
    ]
    v(1em)
  }
  
  // Date
  if date != none {
    align(center)[
      #text(size: 0.9em, style: "italic")[#date]
    ]
    v(2em)
  }
  
  // Abstract
  if abstract != none {
    block(
      width: 90%,
      inset: 1em,
      fill: rgb("#f9f9f9"),
      radius: 4pt,
      [
        #text(weight: "bold", size: 1.1em)[Abstract]
        #v(0.5em)
        #abstract
      ]
    )
    v(2em)
  }
  
  // Table of contents
  if toc {
    block(
      width: 100%,
      {
        text(weight: "bold", size: 1.3em)[Contents]
        v(0.5em)
        outline(depth: 3, indent: auto)
      }
    )
    pagebreak()
  }
  
  // Main document
  if cols == 1 {
    doc
  } else {
    columns(cols, doc)
  }
}

// Some definitions presupposed by pandoc's typst output.
// These must come BEFORE the #show rule since the document body uses them
#let blockquote(body) = [
  #set text(size: 0.92em)
  #block(inset: (left: 1.5em, top: 0.2em, bottom: 0.2em))[#body]
]

#let horizontalrule = [
  #line(start: (25%,0%), end: (75%,0%))
]

#let endnote(num, contents) = [
  #stack(dir: ltr, spacing: 3pt, super[#num], contents)
]

#show terms: it => {
  it.children
    .map(child => [
      #strong[#child.term]
      #block(inset: (left: 1.5em, top: -0.4em))[#child.description]
    ])
    .join()
}

// Apply template function with Pandoc variables
#show: doc => conf(
$if(title)$
  title: [$title$],
$endif$
$if(author)$
  authors: (
$for(author)$
$if(author.name)$
    ( name: [$author.name$],
      affiliation: [$if(author.affiliation)$$author.affiliation$$endif$],
      email: "$if(author.email)$$author.email$$endif$" ),
$else$
    ( name: [$author$],
      affiliation: [],
      email: "" ),
$endif$
$endfor$
  ),
$endif$
$if(date)$
  date: [$date$],
$endif$
$if(abstract)$
  abstract: [$abstract$],
$endif$
$if(lang)$
  lang: "$lang$",
$endif$
$if(region)$
  region: "$region$",
$endif$
$if(margin)$
  margin: ($for(margin/pairs)$$margin.key$: $margin.value$,$endfor$),
$endif$
$if(papersize)$
  paper: "$papersize$",
$endif$
$if(mainfont)$
  font: ("$mainfont$",),
$endif$
$if(fontsize)$
  fontsize: $fontsize$,
$endif$
$if(section-numbering)$
  section-numbering: "$section-numbering$",
$endif$
$if(toc)$
  toc: $toc$,
$endif$
$if(columns)$
  cols: $columns$,
$endif$
  doc,
)

// Document body inserted here by pandoc
$body$
