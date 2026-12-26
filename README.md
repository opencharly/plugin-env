# plugin-env

The capability type `env`: an environment variable that one node takes and another sets.

## What it provides

- `type:env` — an entry of `need:` or `use:` for a variable that the software reads, and an entry of `provide:` that
  sets it.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  env: '@github.com/opencharly/plugin-env:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-env/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then says which variables its software reads, and another node of the same deployment sets them:

```yaml
search:
  description: Searches your documents.
  need:
    env:
      SEARCH_API_URL: {}
  use:
    env:
      SEARCH_LOG_LEVEL: {default: info}

team-search:
  description: The search of the web team.
  require: [search]                 # puts both nodes into one deployment
  provide:
    env:
      SEARCH_API_URL: {value: "https://api.example.com"}
```

- Under `need:`, the deployment ends with an error when no node sets the variable.
- Under `use:`, the variable can be set, and `default:` is its value when nothing sets it. Without a `default:`, the
  software does not get the variable at all.
- `value:` and `default:` are text, so write a number in quotes: `"3"`.
- A password or a token is no `env`: the type `secret` keeps its value out of the repository.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-env/plugin-env/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
