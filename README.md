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

- `projection` lists the pages to make. Without it, the site makes all of them:

  | Name | The pages |
  |---|---|
  | `recipe` | one for each skill |
  | `cli` | one for each command |
  | `registry` | the words that plugins serve, such as the kinds and the check verbs |
  | `candy` | one for each candy, the parts that boxes are made of |
  | `box` | one for each box, the container images |
  | `plugin` | one for each plugin |
  | `landing` | the landing page |

- `landing` is the file the landing page is made from, `README.md` unless you name another. It counts only
  when `projection` makes that page.

Only `description` is required. Run `charly box validate` in the repository's root to check the entry. It
refuses, for example, `projection: [landing, landing]`, because a page is listed once, and any name that is
not in the table.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-doc/plugin-doc/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
