# Blogging Workflow

`articles/` is the source of truth for published writing. Each article lives in its own directory:

- `articles/<id>/index.md`
- `articles/<id>/assets/...` for article-local files if needed later

Article files use TOML front matter with a small portable schema:

```toml
+++
id = "bug-ttl"
title = "Bug Story: It's not you, it's the environment"
author = ["Athul Suresh"]
date = "2020-05-03"
slug = "bug-ttl"
url = "/posts/bug-ttl/"
article_kind = "essay"
tags = ["life"]
draft = false
+++
```

Required fields:

- `id`
- `title`
- `date`
- `slug`
- `url`
- `article_kind`

Notes:

- `id` is the stable internal identifier.
- `url` is the article's public URL, spelled out in full so it never changes as a side effect of layout, section or tooling changes. `make new-*` fills it in: `/notes/<slug>/` for notes, `/posts/<slug>/` for essays and reviews. Never change it after publishing.
- `article_kind` is `essay`, `note`, or `review`.
- The home page and archive list essays and notes together; reviews appear on `/books/`.

Published URLs never change. `published-urls.txt` records every URL the site has published (pages and feeds, not pagination). `make check` fails if any of them is missing from the build, and `make ship` adds new ones. If removing a URL really is intentional, delete its line from that file.

## Commands

Common workflows through `make`:

Writing and publishing:

```sh
make new-note TITLE="What I learned"   # or new-post / new-review
# write in articles/<slug>/index.md
make serve                             # optional preview at http://localhost:1313
make ship                              # publish
```

Publishing is a push to `main`: Cloudflare Pages regenerates the Hugo content and builds the site on every push. `make ship` runs `make check` (tests plus a local build), records new URLs in `published-urls.txt`, commits `articles/`, `books/`, `static/` and that file, pulls in any commits made elsewhere (e.g. GitHub's web editor) and pushes. The commit message lists the changed articles; override it with `make ship MSG="..."`. It warns when a shipped post still has `draft = true`, since drafts aren't built.

Committing and pushing by hand works just as well. Only commit source files; generated files are git-ignored.

`make new-post` and `make new-review` start as drafts (`draft = true`); flip it to `false` when the post is ready. `make new-note` starts published.
`make new-review` prefixes the title as `Book Review: ...` automatically and adds its `BOOK_AUTHOR` value as `book_author` in the front matter.

Other commands:

```sh
make help
make check               # tests + local build + published-URL check, no commit
make sync                # regenerate content/ from articles/
make import-goodreads
make fetch-book-covers
```

Import Goodreads reviews with non-empty `My Review` values into `articles/`:

```sh
env GOCACHE=/tmp/blog-gocache go run ./cmd/blogsync import-goodreads
```

The Goodreads importer:

- reads `goodreads_export.csv`
- creates review articles with titles prefixed as `Book Review: ...`
- uses `Date Read` as the post date, falling back to `Date Added`
- stores Goodreads metadata in front matter
- refuses to overwrite existing article directories

Download book covers into `static/book-covers/`:

```sh
make fetch-book-covers
```

## Generated Content

`content/posts/`, the individual Markdown files in `content/notes/` and `data/rated_books.json` are generated and git-ignored, as is Hugo's `public/` output. Do not edit them manually. The Notes page introduction is hand-authored in `content/notes/_index.md`.

## Deployment

Cloudflare Pages (build system v3) builds every push to `main`:

- Build command: `go run ./cmd/blogsync sync && hugo -b $CF_PAGES_URL`
- Build output: `public`
- Variables: `HUGO_VERSION` pins Hugo; `CF_PAGES_URL` is set to `https://athulsuresh.com`.

The Hugo-only pages remain hand-authored:

- `content/archive.md`
- `content/search.md`
