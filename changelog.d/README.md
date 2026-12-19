# Changelog fragments

Each pull request with a user-visible change adds a kebab-case Markdown file here, such as `changelog.d/rainy-day-courtyard.md`, instead of editing `CHANGELOG.md`.

```markdown
### Fixed

- Keep the cat on the bridge after a jump. (#12 by @alice)
```

- Use only the `###` headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`.
- Write one sentence per bullet, at most 120 characters, describing what players notice.
- End each bullet with its issue and pull request numbers and their authors.

A release rewrites `CHANGELOG.md` from these fragments and deletes them.
