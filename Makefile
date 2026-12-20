SHELL := /bin/zsh

GO ?= go
HUGO ?= hugo
PYTHON ?= python3
GOCACHE ?= /tmp/blog-gocache
BLOGSYNC := env GOCACHE=$(GOCACHE) $(GO) run ./cmd/blogsync
TODAY := $(shell date +%F)

.PHONY: help test sync build serve check ship import-goodreads fetch-book-covers new-post new-note new-review

help:
	@printf "Common workflows:\n"
	@printf "  make new-post TITLE='Title'\n"
	@printf "  make new-note TITLE='What I learned'\n"
	@printf "  make new-review TITLE='Book Title' BOOK_AUTHOR='Author Name'\n"
	@printf "  make import-goodreads\n"
	@printf "  make fetch-book-covers\n"
	@printf "  make serve                 # preview at http://localhost:1313\n"
	@printf "  make ship                  # check, commit and push to publish\n"
	@printf "  make check                 # tests + local build, no commit\n"

test:
	@env GOCACHE=$(GOCACHE) $(GO) test ./...

sync:
	@$(BLOGSYNC) sync

build: sync
	@$(HUGO) --cleanDestinationDir

# Also re-syncs articles/ and books/ into content/ on every edit, so the
# browser reloads as you write.
serve: sync
	@$(BLOGSYNC) watch & watcher=$$!; \
	trap 'kill $$watcher 2>/dev/null' EXIT INT TERM; \
	$(HUGO) server -D --disableFastRender

# Tests plus a full local build, to catch problems before pushing. Also fails
# if any URL in published-urls.txt has disappeared: published URLs never change.
check: test build
	@$(BLOGSYNC) check-urls

# Publish: check, record new URLs, commit articles/, books/, static/ and
# published-urls.txt, then push to main.
# Cloudflare Pages builds and deploys every push. MSG overrides the
# commit message, which otherwise lists the changed articles.
ship: check
	@branch="$$(git rev-parse --abbrev-ref HEAD)"; \
	if [[ "$$branch" != "main" ]]; then echo "On '$$branch'; switch to main to publish."; exit 1; fi; \
	$(BLOGSYNC) record-urls || exit 1; \
	git add -- articles books static published-urls.txt; \
	if git diff --cached --quiet; then echo "Nothing new to publish."; exit 0; fi; \
	for f in $$(git diff --cached --name-only --diff-filter=AM -- 'articles/*/index.md'); do \
		if grep -q '^draft = true' "$$f"; then echo "Note: $$f is a draft (draft = true), so it won't appear on the site."; fi; \
	done; \
	msg="$(MSG)"; \
	if [[ -z "$$msg" ]]; then \
		slugs="$$(git diff --cached --name-only -- articles | cut -d/ -f2 | sort -u | paste -sd, - | sed 's/,/, /g')"; \
		if [[ -n "$$slugs" ]]; then msg="Publish $$slugs"; else msg="Update site files"; fi; \
	fi; \
	git commit -q -m "$$msg" && \
	git pull -q --rebase --autostash origin main && \
	git push -q origin main && \
	echo "Pushed: $$msg" && echo "Cloudflare is deploying it now."

import-goodreads:
	@$(BLOGSYNC) import-goodreads

fetch-book-covers:
	@$(BLOGSYNC) fetch-book-covers
	@printf 'Manual cover: save the image as static/book-covers/<article-slug>.jpg\n'

new-post:
	@$(MAKE) _new-article ARTICLE_KIND=essay TITLE="$(TITLE)"

new-note:
	@$(MAKE) _new-article ARTICLE_KIND=note DRAFT=false TITLE="$(TITLE)"

new-review:
	@if [[ -z "$(TITLE)" ]]; then \
		echo "TITLE is required. Example: make new-review TITLE='The Left Hand of Darkness'"; \
		exit 1; \
	fi
	@slug="book-review-$$($(PYTHON) -c 'import re, sys; title=sys.argv[1].strip().lower(); title=re.sub(r"[^a-z0-9]+","-", title); title=re.sub(r"-+","-", title).strip("-"); print(title)' "$(TITLE)")" ; \
	if [[ "$$slug" == "book-review-" ]]; then \
		echo "Could not derive slug from TITLE"; \
		exit 1; \
	fi; \
	$(MAKE) _new-article ARTICLE_KIND=review TITLE="Book Review: $(TITLE)" SLUG="$$slug"

.PHONY: _new-article
_new-article:
	@if [[ -z "$(TITLE)" ]]; then \
		echo "TITLE is required. Example: make new-post TITLE='My New Post'"; \
		exit 1; \
	fi
	@slug="$${SLUG:-$$($(PYTHON) -c 'import re, sys; title=sys.argv[1].strip().lower(); title=re.sub(r"[^a-z0-9]+","-", title); title=re.sub(r"-+","-", title).strip("-"); print(title)' "$(TITLE)")}" ; \
	if [[ -z "$$slug" ]]; then \
		echo "Could not derive slug from TITLE"; \
		exit 1; \
	fi; \
	dir="articles/$$slug"; \
	file="$$dir/index.md"; \
	if [[ -e "$$dir" ]]; then \
		echo "$$dir already exists"; \
		exit 1; \
	fi; \
	mkdir -p "$$dir"; \
	printf '+++\n' > "$$file"; \
	printf 'id = "%s"\n' "$$slug" >> "$$file"; \
	printf 'title = "%s"\n' "$(TITLE)" >> "$$file"; \
	printf 'author = ["Athul Suresh"]\n' >> "$$file"; \
	printf 'date = "%s"\n' "$(TODAY)" >> "$$file"; \
	printf 'slug = "%s"\n' "$$slug" >> "$$file"; \
	if [[ "$(ARTICLE_KIND)" == "note" ]]; then url="/notes/$$slug/"; else url="/posts/$$slug/"; fi; \
	printf 'url = "%s"\n' "$$url" >> "$$file"; \
	printf 'article_kind = "%s"\n' "$(ARTICLE_KIND)" >> "$$file"; \
	if [[ "$(ARTICLE_KIND)" == "review" ]]; then printf 'book_author = "%s"\n' "$(BOOK_AUTHOR)" >> "$$file"; fi; \
	printf 'draft = %s\n' "$${DRAFT:-true}" >> "$$file"; \
	printf '+++\n\n' >> "$$file"; \
	if [[ "$(ARTICLE_KIND)" != "note" ]]; then printf '%s\n' 'Start writing here.' >> "$$file"; fi; \
	echo "Created $$file"; \
	echo "Next steps: write in $$file, then make ship"
