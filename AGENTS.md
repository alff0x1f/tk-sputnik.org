# AGENTS.md

Instructions for coding agents. `CLAUDE.md` imports this file.

Write here only what the code does not show: decisions, limits and traps. Remove a rule when it is out of date.

## Answers

Always use ASD-STE100 (Simplified Technical English) to answer the user.

## Project

Website of the «Спутник» tourism club. Go, PostgreSQL, server-rendered HTML. The interface is in Russian.

## Commands

- `make db` starts a local PostgreSQL on port 5433. `make run` starts the site.
- Before a commit: `make generate format lint test`.

## Architecture

- `cmd/sputnik`: start and graceful shutdown.
- `internal/app`: builds the router, middleware and `/healthz`. Dependencies are passed here by hand.
- `internal/<feature>`: one package per feature, with its handlers and templates. It exposes `Routes`. See `internal/home`.
- `internal/phpbb`: raw copy and import of the old forum, with the commands `cmd/phpbb-copy`, `cmd/phpbb-images` and
  `cmd/phpbb-import`. The download and the import of pictures must use the same list of addresses, from `pictures.go`.
  Posts in the database have ready HTML, which the pages do not escape.
- `internal/wordpress`: raw copy and import of the articles from the old club site, with the commands `cmd/wordpress-copy`
  and `cmd/wordpress-import`. A person decides about the channel and the kind of each post in `articles.tsv`.
- `internal/channels`: channels, topics, comments and the marks of new messages. Comments have exactly two levels.
  A query on topics must use `inLists` or `inArchive` for a list, and `visibleTopic` for one topic. Without them, archived
  or deleted topics come back. «Статьи» and the links between topics show archived topics, but not deleted ones.
  A new action on topics needs its opposite in `topicActions` and in `static/js/topic-actions.js`, because the undo uses it.
  The mode «Выбрать темы» and an action on a whole list must use the same `topicFilter`, so that the action changes only
  the topics that the admin saw. The mode does not load `pages.js`, because the selection is only for the open page.
- `internal/markdown`: changes the texts of members into safe HTML. `posts.source` keeps the text, and the HTML is made only
  once, when the post is saved. `static/js/to-markdown.js` does the opposite change for the topic editor. Change both
  together, and check in a browser that a text stays the same after the change to Markdown and back.
- `internal/media`: files under the hash of their content. Photos come in the same request as the text, with `?photos` in
  the address. Only such a request can be large and slow.
- `internal/ui`: layout and shared templ components.
- `static`: assets, embedded into the binary.

## Rules

- Prefer the standard library. Routes use `net/http` patterns; `routegroup` adds groups and middleware.
- No ORM, no SPA, no npm.
- No extra layers: add a service or an interface only when there is a real need.
- Edit `.templ` files, never `*_templ.go`. Commit the generated files.
- CSS is plain. Take colors and spacing from `static/css/tokens.css`.
- Pages load nothing from other servers. Keep fonts, scripts and styles in `static`; no CDN links.
- Tests wait for a condition, not for a time. Do not put `time.Sleep` before a check. Use `testing/synctest` for code that
  depends on time.

## Branches and commits

- Use the same set of types for branches and commits: `feat`, `fix`, `refactor`, `chore`, `docs`, `ci`, `perf`.
- Name branches `<type>/<short-description>` in lowercase kebab-case, for example `feat/club-demo`.
  Do not add a `codex/` prefix or a date. If an issue exists, put its number after the slash, as in `fix/57-forum-pagination`.
- Use Conventional Commits for commit subjects, including squash commits. Use `<type>: <summary>` or
  `<type>(<scope>): <summary>`. Choose the type for each change. Start the summary with an imperative verb,
  as in `feat: add club demo` or `fix(forum): restore pagination`.

## Pull requests

Merge with squash: `gh pr merge <N> --squash`. Do not wait for CI if `make generate lint test` passed locally on the
same commit, on top of the current `main`, and left no changes in the working tree. For Dependabot pull requests, wait
for green CI. After the merge, check that CI on `main` is green.
