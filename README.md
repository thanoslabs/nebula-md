# nebula.md

[![CI](https://github.com/thanoslabs/nebula-md/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/thanoslabs/nebula-md/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/thanoslabs/nebula-md?sort=semver&display_name=tag)](https://github.com/thanoslabs/nebula-md/releases/latest)
[![Docs site](https://img.shields.io/badge/docs-GitHub%20Pages-blue?logo=github)](https://thanoslabs.github.io/nebula-md/)

A static-site-generator for my obsidian vault.

## Goals

- [x] graph views
- [x] page linking
- [x] header parsing
- [x] light/dark mode
- [ ] plug-and-play
- [x] ci/cd
- [ ] file and text search
- [ ] table contents

## Setup

```
# ./src
go run main.go
```

## Deployment

Once you've generated the files for your static page, the world is your oyster. For static hosting, I've largely relied on github pages since it's free.


## CI and releases

Pull requests and pushes to `main` run Go module verification, formatting, vet, race-enabled tests and a binary build using the Go version specified in `src/go.mod`.

Releases follow the `thanoslabs/template-repo` convention: merging to `main` creates a bare SemVer `X.Y.Z` tag and GitHub release. The merged PR's `major` or `minor` label sets the bump (major wins); otherwise it increments the patch version. The **Release** workflow also supports manual dispatch with an explicit version.

The reusable `.github/workflows/deploy.yml` can be pinned at a release, for example `thanoslabs/nebula-md/.github/workflows/deploy.yml@1.2.3`. A release version freezes both the generator source and reusable workflow for callers; update the version deliberately to adopt changes.

## Tags, graph layouts and search

Add tags and an optional Unicode symbol to a note's front matter.

```yaml
---
title: Split keyboards
tags: [keyboards, hardware]
colour: "#007a86"
symbol: "★"
---
```

The first tag supplies an automatic colour and symbol in both graphs. To give specific tags consistent defaults, add an optional `tag-styles.json` at the root of your vault.

```json
{
  "keyboards": {"colour": "#4575db", "symbol": "⌨"},
  "hardware": {"colour": "#b94768", "symbol": "⚙"}
}
```

Tag names ignore case. A note can override either field independently, as shown above. Use `colour` or `color` with a quoted three- or six-digit hex value. Use a short symbol (up to eight Unicode code points) or `symbol: none` for a plain dot. Note overrides apply to the graph node only. Tag badges and the legend keep the tag colour.

The 2D graph combines vault links with tag clustering. The first tag pulls most strongly and secondary tags bring groups closer together. Contour lines trace areas of equal page density. The layout settles before it appears and stays fixed. Drag anywhere, including on a node, to pan the whole graph. Scroll or pinch to zoom. Both graphs stop zooming out at 80% of their fitted size. Arrows point from each source page to its target. The graph and `graph.json` form a directed acyclic graph (DAG). The generator visits source pages in sorted order, starting with pages without incoming links. It skips duplicate links, self-links and links back to an ancestor in the current traversal. These omissions affect the diagram only. Article links and `backlinks.json` retain the original relationships.

Hover between nodes to highlight a group. At the initial zoom the first tag defines the parent. Zoom to 1.5 times the fitted scale to reveal the second tag as a subgroup. For example, `tags: [food, reviews]` and `tags: [food, recipes]` share the Food outline and separate into Reviews and Recipes up close. The graph also recognises `tags: [food/reviews]` as a two-level path. Subgroups inherit the parent colour for their outline, label border and default node colour. Individual notes can still override their node colour. The label counts pages inside that outline. Groups need at least two pages and contours must be enabled. A page without a qualifying subgroup keeps the parent highlight. Hover transitions respect reduced-motion preferences. Graph markers show the title and coloured tags without fetching page content. Internal article links still load excerpts on demand over HTTP or HTTPS. Escape dismisses either preview.

The 3D viewer has been removed, including for embeds and builds that still set `NEBULA_GRAPH_MODE=nebula`.

The sidebar graph pins the current page in the centre and groups its links and backlinks by first tag. The generator selects neighbours at build time, filling sparse diagrams up to eight neighbours. The sidebar never downloads the full vault graph. Solid lines indicate actual links, dashed lines indicate suggestions. Drag to pan the entire sidebar graph. Click a neighbour to open its page.

In the full graph, hover over a page to highlight every page connected to it by a chain of links in either direction. Sharing a tag alone does not count as a connection.

Open Search, expand the sidebar graph or press Cmd+K or Ctrl+K to search and explore the vault in one window. Before typing, browse nearby pages. Search highlights matching nodes. Hover a result or use the arrow keys to locate it on the graph. Enter opens the selected page and Escape closes the window. Plain text searches titles, tags and content. Use `tags:keyboards` for an exact tag or `title:keyboards` for part of a title. Combine filters and text with spaces, as in `tags:hardware title:"split keyboards" switches`. All conditions must match. Searches ignore case.


## Performance settings

Set these in `.env` or as environment variables. Environment variables take precedence.

| Setting | Default | Behaviour |
| --- | --- | --- |
| `NEBULA_LOCAL_GRAPH_MAX_NODES` | `12` | Maximum sidebar nodes including the centre. Outgoing links and backlinks take priority over suggestions. The full graph and article link lists remain complete. |
| `NEBULA_RELATED_PAGES` | `8` | Target neighbour count for sparse pages. Set to zero to disable suggestions. |
| `NEBULA_GRAPH_CONTOURS` | `true` | Draw terrain on both graphs. |
| `NEBULA_GRAPH_LABELS_AUTO_HIDE` | `true` | Hide distant labels when zoomed out in the full graph. Zoom in or hover to reveal them. |

Deploy the entire output directory. Articles reference shared assets in `graph/`, including the navigation tree. Search loads `search.json` when opened. Use a clean output directory when upgrading to avoid publishing stale files from earlier builds.
