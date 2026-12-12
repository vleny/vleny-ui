# Project commands for local development. CI runs the go commands directly;
# `just check` is the same gate plus the gofmt rule from docs/DEVELOPMENT.md.
#
# Script recipes use sh. On Windows, keep an sh on PATH (Git Bash ships one).
# Recipe groups need just 1.27+.

mygo_version := "v1.0.0-beta.12.0.20261212123027-d740acb08d47"

# List recipes.
default:
    @just --list

# Compile every package.
[group('check')]
build:
    go build ./...

# Report suspicious constructs.
[group('check')]
vet:
    go vet ./...

# Report suspicious constructs with MyGo's own vet pass.
[group('check')]
mygo-vet:
    go run github.com/egoist/mygo/cmd/mygo@{{mygo_version}} vet .

# Run the tests.
[group('check')]
test:
    go test ./...

# Rewrite sources with gofmt.
[group('check')]
fmt:
    gofmt -w .

# Fail when gofmt would change a tracked file.
[group('check')]
fmt-check:
    #!/usr/bin/env sh
    set -eu
    # Only tracked files: worktrees and build output live under ignored paths.
    changed=$(git ls-files -z -- '*.go' | xargs -0 gofmt -l)
    if [ -n "$changed" ]; then
        printf 'gofmt would change:\n%s\n' "$changed" >&2
        exit 1
    fi

# Everything CI checks, plus the gofmt gate. Fails fast on formatting.
[group('check')]
check: fmt-check build vet mygo-vet test

# Open the component gallery.
[group('run')]
gallery:
    go run ./cmd/gallery

# Render one gallery page to a PNG: just png <page> <file> [width] [height] [scale] [theme]
[group('render')]
png page out width="1280" height="860" scale="1" theme="dark":
    go run ./cmd/gallery -page {{page}} -png {{out}} -w {{width}} -h {{height}} -scale {{scale}} -theme {{theme}}

# Regenerate every preview PNG the website uses at 2x.
[group('render')]
previews:
    #!/usr/bin/env sh
    set -eu
    for page in overview buttons icons inputs choices pickers \
        navigation overlays data status layout theme settings dock; do
        just png "$page" "website/src/assets/previews/$page.png" 1280 860 2
    done

# Render the five design-review scenes at 2x in both themes.
[group('render')]
scenes:
    #!/usr/bin/env sh
    set -eu
    mkdir -p preview/scenes
    for theme in dark light; do
        for page in overview inputs data overlays navigation; do
            just png "$page" "preview/scenes/$page-$theme.png" 1280 860 2 "$theme"
        done
    done

# Build the documentation site into website/dist.
[group('site')]
docs:
    cd website && bun run build

# Build the docs and serve them at http://localhost:4321.
[group('site')]
website: docs
    cd website && bunx astro preview --port 4321

# Run the gallery in the browser with live reload.
[group('site')]
web:
    go run github.com/egoist/mygo/cmd/mygo@{{mygo_version}} dev -web ./cmd/gallery

# Build the gallery's static web bundle into cmd/gallery/dist/web.
[group('site')]
web-build:
    go run github.com/egoist/mygo/cmd/mygo@{{mygo_version}} build -platform web ./cmd/gallery
