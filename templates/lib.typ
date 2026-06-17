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
#let body-font = ("Equity OT A", "Equity A", "Georgia", "Times New Roman")
#let heading-font = ("Concourse OT 3", "Concourse 3", "Arial")
#let title-font = ("Concourse OT 6", "Concourse 6", "Arial")
#let mono-font = ("Triplicate OT B", "Triplicate B", "Courier New")

// ---- Default confidentiality footer text (generic) ----
#let default-confidentiality = [
  CONFIDENTIAL: This document contains confidential information. Further disclosure
  is prohibited without specific consent or as otherwise legally permissible.
]

// ---- Signature block ----
#let signature-block(name: "", credentials: ()) = {
  block(breakable: false)[
    #v(2em)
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
#let appendix(file-path, subtitle: "Sources of Information") = {
  pagebreak()
  let file-content = none
  let read-error = false
  if type(file-path) != str { read-error = true } else { file-content = read(file-path) }

  if read-error or file-content == none or file-content.trim() == "" {
    heading(level: 1)[Appendix — #subtitle]
    text(fill: red)[Error: File is empty or could not be read: #file-path]
  } else {
    let file-lines = file-content.split("\n").filter(line => line.trim() != "")
    if file-lines.len() == 0 {
      heading(level: 1)[Appendix — #subtitle]
      text(fill: red)[Error: File contains no valid entries: #file-path]
    } else {
      heading(level: 1)[Appendix — #subtitle]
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
