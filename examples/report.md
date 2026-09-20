---
title: "Streetlight Retrofit Options"
author: "A. Placeholder"
date: "2026-09-20"
show-cover: true
show-toc: true
toc-depth: 2
section-page-breaks: true
confidentiality: "Working draft — figures are illustrative and not for tender."
letterhead:
  name: "Placeholder Engineering"
  contact:
    - "555-0100"
    - "office@example.invalid"
  address:
    - "1 Sample Way"
    - "Anytown, ZZ 00000"
bibliography: references.bib
signature:
  name: "A. Placeholder"
  credentials:
    - "Principal Engineer"
    - "Placeholder Engineering"
appendix: sources.txt
appendix-title: "Appendix A: Data Sources"
---

# Introduction

This report sets out three options for replacing the lamps on the depot access
road and recommends one of them. It is also the worked example that ships with
mdtypst, so it deliberately exercises every feature the bundled template
offers: a cover page with a letterhead column, a table of contents, headings at
three levels, a block quotation, a table, an inline citation, a cross-reference
that prints the page it points at, a footer notice, a signature block, and an
appendix built from a file list.

The road carries eighty-one luminaires over 2.4 kilometres. All of them are
high-pressure sodium fittings installed in a single campaign, and all of them
are now past the service life the original specification assumed. Nothing has
failed outright. The question is what to install when they do.

## Scope

Three things are inside the scope of this assessment: the luminaires
themselves, the control gear inside each column, and the photocell that decides
when the run switches on. Three things are outside it: the columns, the
underground feed, and the distribution board at the depot end. Where a column
is named below it is only as a location.

## Method

Each option was costed over a twenty-year horizon on the same three inputs —
installed capital cost, annual energy at the current tariff, and a replacement
schedule derived from the manufacturer's rated life. No discount rate has been
applied, because the comparison is between options rather than against a
do-nothing baseline, and a rate chosen now would move all three totals in the
same direction<!--raw-typst @iesna2020-->.

# Options

## Option A: like-for-like replacement

Replace each failed sodium lamp with the same fitting as it fails. This is what
happens by default if nothing is decided, which is the main argument for
describing it: it is the option that gets chosen by not choosing.

Capital cost is the lowest of the three and is spread across whatever years the
failures happen to fall in. Energy cost is the highest, and it is the term that
dominates the twenty-year total. The schedule is also the least predictable: a
fitting that has outlived its rated life may run for another six years or fail
next winter, and the depot has no way to tell which.

## Option B: retrofit lamp, existing fitting

Fit an LED retrofit lamp into the existing housing, keeping the column, the
bracket and the canopy. The gear tray is replaced; everything else stays.

> A retrofit lamp inherits the optical design of the housing it goes into. The
> housing was designed around a source of a different shape, so the light it
> puts on the road is not the light either component was specified for.

That is the substantive objection to Option B, and it is not a small one. The
depot road is straight, lightly used after dark, and has no pedestrian
footway — so the spill and uniformity penalties matter less here than they
would on a residential street. On a street with a footway, the objection would
probably be decisive.

### Gear compatibility

Eleven of the eighty-one columns carry a gear tray from a later production
batch with a different terminal block. Those eleven need a different tray part
number. They are identified in the survey data listed in
[Appendix A](#appendix-a-data-sources).

## Option C: full luminaire replacement

Replace the whole fitting with a modern LED luminaire on the existing bracket.
Highest capital cost, lowest energy cost, longest and most predictable
replacement interval.

### Dimming

Option C is the only one of the three whose control gear can be dimmed on a
schedule. The depot road is empty between midnight and five, and a scheduled
reduction over those hours removes roughly a fifth of the annual energy without
any change to the lit hours. The figure is quoted from the gear datasheet and
has not been measured on site.

# Comparison

All three options are costed on the same inputs, described under
[Method](#method). Figures are per-run totals over twenty years and are
illustrative.

| Option | Installed cost | Annual energy | Replacements | 20-year total |
|---|---|---|---|---|
| A — like-for-like | Lowest | Highest | Most frequent, least predictable. A fitting past its rated life may run for years or fail next season, and there is no way to tell which from the outside. | Highest |
| B — retrofit lamp | Middle | Low | One scheduled replacement at about year twelve | Middle |
| C — full luminaire | Highest | Lowest | None expected inside the horizon | Lowest |

The ranking does not change under any tariff the assessment tested. What
changes is the size of the gap: at a low tariff the three totals converge and
the decision becomes one about predictability rather than money.

# Recommendation

Option C, with the dimming schedule enabled from commissioning.

The recommendation rests on the replacement interval rather than on the energy
saving. Option B's twenty-year total is close enough to Option C's that energy
alone would not decide it, but Option B carries a scheduled intervention inside
the horizon and Option C does not. On a road where every access closure has to
be booked around depot operations, an option with no planned closures is worth
more than the cost difference suggests<!--raw-typst @bs5489-->.

The eleven non-standard columns noted under
[Gear compatibility](#gear-compatibility) do not affect the recommendation.
Option C replaces the whole fitting, so the tray variation stops mattering at
the point the work is done.
