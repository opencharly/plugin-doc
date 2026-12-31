# DESIGN.md — plugin-doc: the kind `doc`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the kind `doc`, which this repository serves. Its rules have ids of their own, `D-SITE-<n>`.

**D-SITE-1 The kind `doc` is a repository's part of the documentation site; `description` is the only
required field.**

**D-SITE-2 `projection` names the pages the site makes from the repository: `recipe` (one for each skill),
`cli` (one for each command), `registry` (one for the words that plugins serve), `candy`, `box`, `plugin`
and `landing`, each listed once.** Without `projection` the site makes every kind of page, the landing page
too; a page listed twice is refused.

**D-SITE-3 `landing` names the file the landing page is made from, `README.md` unless written.** It counts
only when `projection` makes that page.

**D-SITE-4 `hand_authored` names the parts of the site that people write; the generator never changes
them.**

## Shapes

`schema/doc.cue` holds `#Doc`, `_docProjection` and its derived word list.
