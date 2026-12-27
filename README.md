# plugin-doc

The kind `doc`: what the documentation site takes from a repository.

## What it provides

- `kind:doc` — which pages the site makes from the repository, and from which file it makes the landing
  page.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
site:
  doc:
    description: The reference pages of this repository.
    projection: [landing, candy, box]
    landing: docs/start.md
```

This repository gives the site a landing page, made from `docs/start.md`, and one page for each of its
candies and boxes. Only `description` has to be there. Without `projection`, the site makes every kind of page,
the landing page too, and without `landing` it makes that one from `README.md`. Run `charly box validate` in the
repository's root to check the entry. It refuses, for example, `projection: [landing, landing]`, because a
page is listed once.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-doc/plugin-doc/

## OpenCharly

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
