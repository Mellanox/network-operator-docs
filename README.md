# NVIDIA Network Operator Documentation

For official documentation, go to:

https://docs.nvidia.com/networking/software/cloud-orchestration/index.html

The site is built with [Fern](https://buildwithfern.com) following the
[NVIDIA Fern guide](https://gitlab-master.nvidia.com/fern-documentation/guides/-/blob/main/README.md).

## Layout

```text
fern/
  fern.config.json      # Fern organization and CLI version
  docs.yml              # Site settings, theme, versions, variable profile
  redirects.yml         # Old Sphinx *.html URLs -> Fern URLs
docs/
  index.yml             # Navigation
  common/vars.yml       # Shared variables (versions, repositories, ...)
  images/               # Pictures referenced by the pages
  **/*.mdx              # Pages
```

## Variables

`docs/common/vars.yml` holds the shared values that pages reference as `${name}`,
under a single `vars:` key. Fern reads it through the `default` profile in
`fern/docs.yml`, and the version entry opts in with `profile: default`. Reference
a value from any page, including code blocks, as `${name}`:

```mdx
Install Network Operator ${network_operator_version}:

    helm install network-operator nvidia/network-operator --version ${helm_chart_version}
```

Not every version-specific value comes from `vars.yml`. The image tags and digests
in `docs/advanced/images-sha256.mdx` and the chart defaults in
`docs/customizations/helm.mdx` are written out as literal text, so changing
`vars.yml` does not update them.

Rules for variables:

- Names use letters, digits and underscores. A hyphenated name such as
  `${helm-chart-version}` is not replaced.
- A name that is not defined is left as written, so shell variables in code blocks
  keep working. Never define `KERNEL_VERSION`, `RH_USERNAME` or `RH_PASSWORD`,
  because the docs use them as shell variables.

This branch holds the v26.4.2 docs. The main branch publishes it as a pinned
version: its `fern/docs.yml` has a version entry whose `ref` is a commit of this
branch and whose `profile` points at `fern/vars/v26.4.2.yml` on main. Fern reads
the variables of that profile from main, not from the pinned commit, so that file
must be a copy of `docs/common/vars.yml` as it is at the `ref`. After changing
`vars.yml` here, refresh the copy on main and update the `ref` to the new commit.
The `default` profile and `docs/common/vars.yml` in this branch are used for the
local preview and for building from this branch directly.

The version `display-name` and `slug` in `fern/docs.yml` are written out, not taken
from `vars.yml`, because Fern's production publish reads a variable reference in
that file as an environment variable and fails when it is not set. Update them by
hand together with `network_operator_version`.

## Build and preview

Requires Node.js 18 or newer. The Fern CLI version in `fern/fern.config.json` must
be 5.215.0 or newer, because `profile` on a version entry needs it.

```bash
make docs-check      # validate (fern check)
make docs-preview    # serve on http://localhost:3000
```

Every Fern command runs from the repository root. Restart `docs-preview` after
editing `docs/common/vars.yml` or `fern/docs.yml`. The NVIDIA theme is applied only
when you are logged in (`npx fern-api login`) or `FERN_TOKEN` is set.

## Callouts and other components

| reStructuredText | Fern MDX |
| --- | --- |
| `.. note::` | `<Note>...</Note>` |
| `.. warning::` | `<Warning>...</Warning>` |
| `\|name\|` with `.. \|name\| replace::` | `${name}` with `docs/common/vars.yml` |
| `.. list-table::` | a Markdown table |
| `:doc:` / `:ref:` | `[text](/path/to/page#anchor)` |
## Publishing

- Pull requests run `fern check` and, for branches in this repository, post a
  preview link (`fern-docs-ci.yml`, `fern-docs-preview-*.yml`).
- Push a `docs/v*` tag, or run the "Publish Fern Docs" workflow, to publish
  (`publish-fern-docs.yml`).

Both preview and publish need the `FERN_TOKEN` repository secret.
