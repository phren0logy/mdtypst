---
title: "Comprehensive Markdown Example"
author:
  - name: "Your Name"
    affiliation: "Your Organization"
    email: "email@example.com"
date: "December 11, 2025"
abstract: |
  This document demonstrates all Pandoc-compatible Markdown features
  supported by mdtypst. It serves as both a reference guide and a test
  file for the markdown-to-Typst conversion workflow.
toc: true
section-numbering: "1."
# Note: No template field specified - uses bundled default template
---

# Introduction

This example file showcases Pandoc's extended Markdown syntax and how it converts to Typst format using **mdtypst**. Each section demonstrates different Markdown features that work seamlessly with the conversion pipeline.

## About This Document

- **Purpose**: Demonstrate Pandoc Markdown features
- **Audience**: Anyone using mdtypst for document creation
- **Scope**: Covers all common Markdown syntax elements

# Text Formatting {#text-formatting}

## Basic Inline Formatting

You can format text in various ways:

- **Bold text** using `**double asterisks**` or `__double underscores__`
- *Italic text* using `*single asterisks*` or `_single underscores_`
- ***Bold and italic*** using `***triple asterisks***`
- ~~Strikethrough~~ using `~~tildes~~`
- `Inline code` using `` `backticks` ``
- [Small caps]{.smallcaps} using inline attributes

## Subscripts and Superscripts

Chemical formulas use subscripts: H~2~O, CO~2~

Mathematical expressions use superscripts: E = mc^2^, x^2^ + y^2^ = z^2^

## Smart Punctuation

Pandoc automatically converts:

- "Straight quotes" to "curly quotes"
- 'Single quotes' work too
- Em-dashes---like this
- En-dashes for ranges: 1--10
- Ellipses... become proper ellipses

# Lists

## Unordered Lists

Simple bullet list:

- First item
- Second item
- Third item

Nested bullet lists:

- Top level item
  - Nested item
  - Another nested item
    - Even deeper
- Back to top level

## Ordered Lists

Numbered list:

1. First step
2. Second step
3. Third step

With nested items:

1. Main point one
   a. Sub-point a
   b. Sub-point b
2. Main point two
   i. Roman numeral i
   ii. Roman numeral ii

## Definition Lists

Term 1
:   Definition of term 1

Term 2
:   First definition of term 2
:   Second definition of term 2 (yes, multiple definitions are supported!)

Complex term
:   A definition can contain multiple paragraphs.

    It can also include code blocks:

    ```
    def example():
        return "Hello"
    ```

# Links and References

## Inline Links

Visit [Typst](https://typst.app) or [Pandoc](https://pandoc.org) for more information.

## Reference Links

This is [a reference link][ref1] and here's [another one][ref2].

You can also use [implicit reference links] by using the link text as the reference.

[ref1]: https://typst.app "Typst Homepage"
[ref2]: https://pandoc.org "Pandoc Homepage"
[implicit reference links]: https://github.com

## Automatic Links

Pandoc automatically converts bare URLs: https://github.com

Email addresses work too: email@example.com

## Internal Cross-References

You can reference other sections: See [Text Formatting](#text-formatting) above, or [Tables](#tables) below.

# Code

## Inline Code

Use `inline code` for short code snippets, variables like `$variable`, or commands like `mdtypst example.md --watch`.

## Fenced Code Blocks

Code blocks with syntax highlighting:

```python
def fibonacci(n):
    """Calculate the nth Fibonacci number."""
    if n <= 1:
        return n
    return fibonacci(n-1) + fibonacci(n-2)

# Example usage
result = fibonacci(10)
print(f"The 10th Fibonacci number is: {result}")
```

```javascript
// JavaScript example
const greet = (name) => {
    return `Hello, ${name}!`;
};

console.log(greet("World"));
```

```bash
# Shell script example
#!/bin/bash
for file in *.md; do
    mdtypst "$file" --watch
done
```

Code block without syntax highlighting:

```
Plain text code block
  with preserved
    indentation
```

# Tables {#tables}

## Simple Pipe Table

| Feature      | Supported | Notes                  |
|--------------|-----------|------------------------|
| Headers      | Yes       | All levels 1-6         |
| Lists        | Yes       | Ordered and unordered  |
| Code blocks  | Yes       | With syntax highlight  |
| Tables       | Yes       | Multiple styles        |
| Footnotes    | Yes       | Pandoc style           |

## Table with Alignment

| Left aligned | Center aligned | Right aligned |
|:-------------|:--------------:|--------------:|
| Left         | Center         | Right         |
| Text         | Text           | Text          |
| 1            | 2              | 3             |

## Table with Complex Content

| Language | Example Code         | Description            |
|----------|----------------------|------------------------|
| Python   | `print("Hello")`     | Print to console       |
| Bash     | `echo "Hello"`       | Shell echo command     |
| Typst    | `[*Hello*]`          | Bold text in Typst     |

# Blockquotes

## Simple Blockquote

> This is a blockquote. It can span multiple lines and will be
> formatted as a distinct block of text, typically indented or
> styled differently from regular paragraphs.

## Nested Blockquotes

> This is the first level of quoting.
>
> > This is nested blockquote.
> >
> > > You can nest quite deeply.
>
> Back to the first level.

## Blockquote with Other Elements

> ### Quoted Heading
>
> - Blockquotes can contain
> - Lists and other elements
>
> ```python
> # Even code blocks
> print("Inside a blockquote!")
> ```

# Horizontal Rules

Horizontal rules separate content:

---

You can also create them with asterisks:

***

Or underscores:

___

# Footnotes

Here's a sentence with a footnote[^1]. And here's another one with a longer note[^longnote].

You can also use inline footnotes^[This is an inline footnote.] which are more convenient for short notes.

[^1]: This is the first footnote.

[^longnote]: Here's a footnote with multiple paragraphs and code.

    Indent paragraphs to include them in the footnote.

    ```python
    # You can include code in footnotes
    def example():
        return "footnote code"
    ```

    Add as many paragraphs as you like.

# Line Blocks

Line blocks preserve line breaks, useful for addresses or poetry:

| 123 Main Street
| Suite 456
| Anytown, ST 12345

| **Poetry Example**
| Roses are red,
| Violets are blue,
| Markdown is awesome,
| And Typst is too!

# Advanced Features

## Native Typst Code

You can embed raw Typst code using fenced code blocks with `{=typst}`:

```{=typst}
#figure(
  rect(
    fill: gradient.linear(rgb("#e4e5e6"), rgb("#0010f0")),
    width: 100%,
    height: 2cm,
    radius: 4pt
  )[
    #align(center + horizon)[
      #text(fill: white, size: 14pt, weight: "bold")[
        Native Typst Figure
      ]
    ]
  ],
  caption: [A gradient rectangle created with native Typst code]
) <fig:typst-example>
```

You can reference the figure using Typst syntax: `@fig:typst-example`.

## Custom Typst Styling

```{=typst}
#block(
  fill: rgb("#f0f0f0"),
  inset: 1em,
  radius: 4pt,
  width: 100%
)[
  #text(size: 11pt)[
    This is a custom styled block using Typst code.
    You have full access to Typst's powerful layout system!
  ]
]
```

## Mixing Markdown and Typst

You can seamlessly mix Markdown and Typst:

Regular Markdown paragraph with **bold** and *italic* text.

```{=typst}
#align(center)[
  #text(size: 16pt, fill: blue)[
    Centered blue heading from Typst
  ]
]
```

Back to regular Markdown.

# Mathematical Expressions

Inline math: The quadratic formula is $x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}$.

Display math:

$$
\int_0^\infty e^{-x^2} dx = \frac{\sqrt{\pi}}{2}
$$

Matrix example:

$$
\begin{bmatrix}
a & b \\
c & d
\end{bmatrix}
$$

# Comments and Metadata

<!-- This is a comment that won't appear in the output -->

You can use HTML-style comments for notes to yourself.

# Conclusion

This document has demonstrated:

1. ✅ All major Pandoc Markdown features
2. ✅ Proper syntax that works with mdtypst
3. ✅ Integration with Typst via raw blocks
4. ✅ Professional document formatting
5. ✅ Best practices for markdown authoring

## Next Steps

To use this as a template:

```bash
# Convert to Typst
mdtypst example.md

# Watch mode with PDF + HTML preview
mdtypst example.md --watch

# PDF only (no HTML)
mdtypst example.md --watch --no-html
```

## Resources

- [Pandoc Manual](https://pandoc.org/MANUAL.html)
- [Typst Documentation](https://typst.app/docs/)
- [mdtypst Repository](https://github.com/yourusername/mdtypst)

---

*Document generated with mdtypst - a general-purpose Markdown to Typst converter.*
