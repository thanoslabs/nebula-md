package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

//go:embed clusters.js
var clustersJS string

//go:embed preview.css
var previewCSS string

//go:embed preview.js
var previewJS string

//go:embed site.css
var siteCSS string

//go:embed site.js
var siteJS string

func graphScript(cfg SiteConfig) string {
	return fmt.Sprintf("const contoursEnabled = %t, autoLabels = %t;\n", cfg.Contours, cfg.AutoLabels) + styledUI(cfg.TagStyles) + "\n" + relatedJS + "\n" + previewJS
}

func writeAssets(cfg SiteConfig, nav []byte) error {
	for name, content := range map[string]string{
		"site.css": siteCSS + "\n" + previewCSS,
		"site.js":  graphScript(cfg) + "\n" + localJS + "\n" + siteJS,
		"nav.js":   "window.navTree = " + string(nav) + ";",
	} {
		if err := os.WriteFile(filepath.Join(OutputDir, "graph", name), []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

//go:embed ui.js
var uiJS string

//go:embed related.js
var relatedJS string

//go:embed local.js
var localJS string

// generateHTMLTemplate produces the full HTML page for a rendered markdown file.

func generateHTMLTemplate(title string, htmlContent string, sourcePath string, pageGraph *PageGraph, siteCfg SiteConfig) string {
	pageGraphJSON, _ := json.Marshal(pageGraph)
	backlinksHTML := buildBacklinksHTML(pageGraph, siteCfg.ShowLinks)
	tagsHTML := buildTagsHTML(pageGraph)
	tocHTML := buildTocHTML(pageGraph)
	breadcrumbsHTML := buildBreadcrumbsHTML(sourcePath)
	siteNameJS, _ := json.Marshal(siteCfg.SiteName)

	// Tables need a scroll container of their own so a wide table never forces
	// the whole page to scroll sideways.
	htmlContent = wrapTables(htmlContent)

	prefix := strings.Repeat("../", strings.Count(filepath.ToSlash(sourcePath), "/"))
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" data-theme="%[11]s">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><circle cx='16' cy='16' r='14' fill='%%23161a22' stroke='%%236bb3d9' stroke-width='2'/><circle cx='10' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='22' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='16' cy='22' r='2.5' fill='%%236bb3d9'/><line x1='10' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='22' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='10' y1='12' x2='22' y2='12' stroke='%%236bb3d9' stroke-width='1.5'/></svg>" type="image/svg+xml">
    <title>%[1]s - %[10]s</title>
    <link rel="stylesheet" href="%[2]sgraph/site.css">
    <script defer src="%[2]sgraph/nav.js"></script>
    <script defer src="%[2]sgraph/site.js"></script>
</head>
<body>
    <div class="mobile-header">
        <button id="mobile-nav-toggle" class="icon-btn" aria-label="Toggle navigation" aria-expanded="false">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/></svg>
        </button>
        <span class="mobile-site-name">%[10]s</span>
        <button id="mobile-search" class="icon-btn" aria-label="Search">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><line x1="16.5" y1="16.5" x2="21" y2="21"/></svg>
        </button>
    </div>
    <div class="nav-scrim" id="nav-scrim"></div>
<div class="layout">
    <aside class="sidebar-nav">
        <div class="site-name">
            <svg class="logo" viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-linecap="round" aria-hidden="true"><line x1="10" y1="12" x2="16" y2="22" stroke-width="1.5"/><line x1="22" y1="12" x2="16" y2="22" stroke-width="1.5"/><line x1="10" y1="12" x2="22" y2="12" stroke-width="1.5"/><circle cx="10" cy="12" r="2.6" fill="currentColor" stroke="none"/><circle cx="22" cy="12" r="2.6" fill="currentColor" stroke="none"/><circle cx="16" cy="22" r="2.6" fill="currentColor" stroke="none"/></svg>
            <span>%[10]s</span>
        </div>
        <div class="sidebar-header">
            <h2>Browse</h2>
            <button class="icon-btn theme-toggle" id="theme-toggle" title="Toggle dark/light mode" aria-label="Toggle dark/light mode"></button>
        </div>
        <button id="open-search" class="search-bar" type="button">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><line x1="16.5" y1="16.5" x2="21" y2="21"/></svg>
            Search
            <kbd id="search-hint">&#8984;K</kbd>
        </button>
        <nav class="nav-tree" id="nav-tree"></nav>
    </aside>
    <main class="content-col">
        %[13]s
        <h1>%[1]s</h1>
        <div class="page-meta">
            <span class="page-meta-left">%[3]s</span>
            <span class="page-meta-right">%[4]s</span>
        </div>
        <div class="markdown-body">
            %[5]s
        </div>
        <footer class="page-footer">
            Created by <a href="https://nebula-md.j6n.dev" target="_blank" rel="noopener">Nebula</a>
        </footer>
    </main>
    <aside class="sidebar-right">
        <div class="graph-header">
            <h2>Graph</h2>
            <button id="open-full-graph" class="icon-btn" title="Full vault graph" aria-label="Open full vault graph">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/></svg>
            </button>
        </div>
        <div id="local-graph"></div>
        %[6]s
        %[7]s
        %[8]s
    </aside>
</div>
<div id="full-graph-overlay" class="full-graph-overlay" style="display:none;">
    <div class="full-graph-modal">
        <div class="full-graph-header">
            <h2>Full Vault Graph</h2>
            <button id="close-full-graph" class="icon-btn" aria-label="Close">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18"/><line x1="18" y1="6" x2="6" y2="18"/></svg>
            </button>
        </div>
        <div id="full-graph-container"><iframe id="graph-iframe" class="full-graph-iframe" src="" style="display:none;"></iframe></div>
    </div>
</div>
<div id="search-overlay" class="search-overlay" style="display:none;">
    <div class="search-modal" role="dialog" aria-modal="true" aria-label="Search">
        <div class="search-header">
            <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><line x1="16.5" y1="16.5" x2="21" y2="21"/></svg>
            <input id="search-input" type="text" placeholder="Search text, tags:keyboards or title:keyboards" autocomplete="off" spellcheck="false" />
            <button id="close-search" class="icon-btn" aria-label="Close search">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="6" y1="6" x2="18" y2="18"/><line x1="18" y1="6" x2="6" y2="18"/></svg>
            </button>
        </div>
        <div id="search-results"></div>
        <div class="search-footer">
            <span><kbd>&#8593;</kbd><kbd>&#8595;</kbd> navigate</span>
            <span><kbd>&#8629;</kbd> open</span>
            <span><kbd>esc</kbd> close</span>
        </div>
    </div>
</div>
<script>
window.siteName = %[12]s;
window.siteTheme = "%[11]s";
window.pageGraphData = %[9]s;
</script>
</body>
</html>`,
		title, prefix,
		pageGraph.ReadingTime,
		pageGraph.Date,
		htmlContent,
		backlinksHTML,
		tagsHTML,
		tocHTML,
		string(pageGraphJSON),
		siteCfg.SiteName, siteCfg.SiteTheme, string(siteNameJS),
		breadcrumbsHTML)
}

// wrapTables puts each markdown table in a horizontally scrollable container so
// wide tables scroll on their own instead of stretching the page.
func wrapTables(htmlContent string) string {
	if !strings.Contains(htmlContent, "<table>") {
		return htmlContent
	}
	s := strings.ReplaceAll(htmlContent, "<table>", "<div class=\"table-wrap\"><table>")
	return strings.ReplaceAll(s, "</table>", "</table></div>")
}

// buildBreadcrumbsHTML renders the folder trail above the page title, e.g.
// "documentation / features" for documentation/features/theming.md. Pages at the
// vault root have no trail and render nothing.
func buildBreadcrumbsHTML(sourcePath string) string {
	dir := filepath.ToSlash(filepath.Dir(sourcePath))
	if dir == "." || dir == "/" || dir == "" {
		return ""
	}
	const chevron = "<svg viewBox=\"0 0 24 24\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2.2\" stroke-linecap=\"round\" stroke-linejoin=\"round\" aria-hidden=\"true\"><polyline points=\"9 6 15 12 9 18\"/></svg>"
	var b strings.Builder
	b.WriteString("<nav class=\"breadcrumbs\" aria-label=\"Breadcrumb\">")
	for i, seg := range strings.Split(dir, "/") {
		if seg == "" {
			continue
		}
		if i > 0 {
			b.WriteString(chevron)
		}
		b.WriteString("<span>" + html.EscapeString(seg) + "</span>")
	}
	b.WriteString("</nav>")
	return b.String()
}

// buildBacklinksHTML renders Links and Backlinks for the sidebar
func buildBacklinksHTML(pg *PageGraph, showLinks bool) string {
	if !showLinks {
		return ""
	}
	if pg == nil || (len(pg.Links) == 0 && len(pg.Backlinks) == 0) {
		return ""
	}
	s := "<div class=\"sidebar-section\"><div class=\"sidebar-links\">"
	if len(pg.Links) > 0 {
		s += "<h3>Links</h3><ul>"
		for _, l := range pg.Links {
			cls := map[bool]string{true: " class=\"stub-link\""}[l.Stub]
			s += fmt.Sprintf("<li><a href=\"%s\"%s>%s</a>%s</li>", l.Href, cls, l.Title, map[bool]string{true: " *(stub)"}[l.Stub])
		}
		s += "</ul>"
	}
	if len(pg.Backlinks) > 0 {
		s += "<h3>Backlinks</h3><ul>"
		for _, bl := range pg.Backlinks {
			s += fmt.Sprintf("<li><a href=\"%s\">%s</a></li>", bl.Href, bl.Title)
		}
		s += "</ul>"
	}
	s += "</div></div>"
	return s
}

// buildTagsHTML renders the tags section for a page
func buildTagsHTML(pg *PageGraph) string {
	if pg == nil || len(pg.Tags) == 0 {
		return ""
	}
	s := "<div class=\"tags\"><span class=\"tags-label\">Tags</span>"
	for _, tag := range pg.Tags {
		s += fmt.Sprintf("<span class=\"tag\">%s</span>", html.EscapeString(tag))
	}
	s += "</div>"
	return s
}

// buildTocHTML renders the table of contents for the sidebar
func buildTocHTML(pg *PageGraph) string {
	if pg == nil || len(pg.TableOfContents) == 0 {
		return ""
	}
	s := "<div class=\"toc\"><h3>On this page</h3><ul class=\"toc-list\">"
	for _, entry := range pg.TableOfContents {
		s += fmt.Sprintf("<li class=\"toc-item level-%d\"><a href=\"#%s\">%s</a></li>", entry.Level, entry.ID, entry.Text)
	}
	s += "</ul></div>"
	return s
}

// generateStubHTML creates a placeholder page for a dead link target
func generateStubHTML(pageID string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><circle cx='16' cy='16' r='14' fill='%%23161a22' stroke='%%236bb3d9' stroke-width='2'/><circle cx='10' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='22' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='16' cy='22' r='2.5' fill='%%236bb3d9'/><line x1='10' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='22' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='10' y1='12' x2='22' y2='12' stroke='%%236bb3d9' stroke-width='1.5'/></svg>" type="image/svg+xml">
    <title>%s — Create Page</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400..700&family=Lilex:wght@400&display=swap');
        :root {
            color-scheme: dark light;
            --bg: #0b0d11; --card: #14181f; --border: rgba(255,255,255,0.08);
            --text: #c7d0dc; --heading: #f1f5f9; --muted: #7d8797; --accent: #e8a34d;
        }
        @media (prefers-color-scheme: light) {
            :root { --bg: #ffffff; --card: #ffffff; --border: rgba(15,23,42,0.09); --text: #3f4855; --heading: #0d1420; --muted: #6b7480; --accent: #b8722a; }
        }
        * { box-sizing: border-box; }
        body {
            margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 24px;
            background: var(--bg); color: var(--text);
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
            font-size: 16px; line-height: 1.7; letter-spacing: -0.006em;
            -webkit-font-smoothing: antialiased;
        }
        .stub { width: 100%%; max-width: 480px; text-align: center; }
        .badge {
            display: inline-flex; align-items: center; gap: 7px; margin-bottom: 20px;
            padding: 5px 12px; border-radius: 999px; font-size: 12px; font-weight: 500;
            background: color-mix(in srgb, var(--accent) 12%%, transparent);
            border: 1px solid color-mix(in srgb, var(--accent) 28%%, transparent); color: var(--accent);
        }
        .badge svg { width: 13px; height: 13px; }
        h1 { margin: 0 0 10px; font-size: 1.7rem; font-weight: 650; letter-spacing: -0.03em; color: var(--heading); line-height: 1.25; overflow-wrap: anywhere; }
        p { margin: 0; color: var(--muted); font-size: 14.5px; }
        code {
            font-family: 'Lilex', ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 0.88em;
            background: var(--card); border: 1px solid var(--border); border-radius: 6px; padding: 2px 6px; color: var(--heading);
        }
    </style>
</head>
<body>
    <main class="stub">
        <span class="badge">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
            Empty note
        </span>
        <h1>%[1]s</h1>
        <p>This page doesn't exist yet. Create <code>%s.md</code> in your vault to fill it in.</p>
    </main>
</body>
</html>`, pageID, pageID, pageID)
}

func writeGraphViewer(graphDir string, graphJSON []byte, cfg SiteConfig) {
	downloadD3(graphDir)
	writeFullGraphViewer(graphDir, graphJSON, cfg)
}

func writeFullGraphViewer(graphDir string, graphJSON []byte, cfg SiteConfig) {
	html := `<!DOCTYPE html>
<html lang="en" data-theme="%s">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="icon" href="data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><circle cx='16' cy='16' r='14' fill='%%23161a22' stroke='%%236bb3d9' stroke-width='2'/><circle cx='10' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='22' cy='12' r='2.5' fill='%%236bb3d9'/><circle cx='16' cy='22' r='2.5' fill='%%236bb3d9'/><line x1='10' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='22' y1='12' x2='16' y2='22' stroke='%%236bb3d9' stroke-width='1.5'/><line x1='10' y1='12' x2='22' y2='12' stroke='%%236bb3d9' stroke-width='1.5'/></svg>" type="image/svg+xml">
    <title>Graph View — %s</title>
    <!-- Follow the reader's theme choice (same-origin localStorage, set by the site's toggle)
         so the graph doesn't open dark inside a light page. -->
    <script>(function(){try{var t=localStorage.getItem('nebula-theme');if(t)document.documentElement.setAttribute('data-theme',t);}catch(e){}})();</script>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400..700&display=swap');
        :root, [data-theme="dark"] {
            color-scheme: dark;
            --bg: #0b0d11; --text: #c7d0dc; --border: rgba(255,255,255,0.09); --heading: #f1f5f9;
            --card-bg: rgba(16,19,25,0.82); --muted: #7d8797; --link: #5eb1ef; --stub: #e8a34d;
            --graph-node: #4e586d; --graph-edge: rgba(255,255,255,0.14);
        }
        [data-theme="light"] {
            color-scheme: light;
            --bg: #ffffff; --text: #3f4855; --border: rgba(15,23,42,0.1); --heading: #0d1420;
            --card-bg: rgba(255,255,255,0.82); --muted: #6b7480; --link: #1a6fd4; --stub: #b8722a;
            --graph-node: #c2cad6; --graph-edge: rgba(15,23,42,0.16);
        }
        html, body { overflow: hidden; height: 100%%; margin: 0; }
        body {
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
            background: var(--bg); color: var(--text); letter-spacing: -0.006em; -webkit-font-smoothing: antialiased;
        }
        #graph { width: 100vw; height: 100vh; overflow: hidden; }
        .node { cursor: pointer; }
        .node circle { fill: var(--tag-color, var(--graph-node)); stroke: none; transition: fill 0.18s, opacity 0.18s; }
        .node.stub circle { fill: var(--stub); }
        .node text { font-size: 11px; font-weight: 500; fill: currentColor; opacity: 0.6; pointer-events: none; transition: opacity 0.2s; }
        .cluster-tip { position: fixed; pointer-events: none; z-index: 10; font-size: 13px; font-weight: 600; padding: 9px 14px; max-width: 75vw; overflow-wrap: anywhere; }
        .link { pointer-events: none; stroke: var(--graph-edge); stroke-width: 1px; transition: stroke-opacity 0.2s, stroke 0.2s; }
        .node.dimmed circle { opacity: 0.14; }
        .node.dimmed text { opacity: 0.16; }
        .link.dimmed { stroke-opacity: 0.12; }
        .node.hovered circle, .node.neighbor circle { stroke: currentColor; stroke-width: 1.5px; }
        .node.hovered text { opacity: 1; }
        .link.connected { stroke: var(--link); stroke-opacity: 0.9; }
        /* Glassy floating panels */
        .panel {
            background: var(--card-bg); border: 1px solid var(--border); border-radius: 12px;
            backdrop-filter: blur(12px) saturate(160%%); -webkit-backdrop-filter: blur(12px) saturate(160%%);
            box-shadow: 0 14px 40px -14px rgba(0,0,0,0.5);
        }
        #legend { position: absolute; top: 20px; right: 20px; padding: 13px 16px; font-size: 12.5px; min-width: 150px; }
        #legend h3 { margin: 0 0 9px; font-size: 10.5px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.09em; color: var(--muted); }
        #legend div { display: flex; align-items: center; gap: 8px; margin: 5px 0; }
        #legend span { display: inline-block; width: 9px; height: 9px; border-radius: 50%%; flex: none; }
        .legend-page { background: var(--link); }
        .legend-stub { background: var(--stub); }
        #focus-controls { position: absolute; bottom: 16px; left: 16px; padding: 9px 12px; font-size: 12px; }
        #limit { background: var(--bg); color: inherit; border: 1px solid var(--border); padding: 5px; border-radius: 6px; width: 48px; }
        .node text:not(.symbol) { paint-order: stroke; stroke: var(--bg); stroke-width: 3px; opacity: .9; }
        .node.dimmed text:not(.symbol) { opacity: .25; }
        .overview .node:not(.hovered):not(.focused):not(.neighbor) text:not(.symbol) { display: none; }
        .node.focused circle { stroke: currentColor; stroke-width: 2px; }
        .node .symbol { opacity: 1; fill: #111; font-size: 13px; }
        #legend { max-height: 40vh; overflow: auto; }
    %s
    </style>
</head>
<body>
    <div id="legend" class="panel">
        <h3>Legend</h3>
        <div><span class="legend-page"></span>Page</div>
        <div><span class="legend-stub"></span>Stub (dead link)</div>
    </div>
    <div id="focus-controls" class="panel">
        <label>Highlight related pages on hover <input id="limit" type="number" min="1" max="100" value="10"></label>
    </div>
    <div id="graph"></div>
    <script src="d3.min.js"></script>
    <script>
    %s
    var graph = %s;
    enablePreviews(new URL('../',location.href));
    if (new URLSearchParams(location.search).has('embed')) {
        document.getElementById('legend').hidden = true;
        document.getElementById('focus-controls').hidden = true;
    }
    const legend = d3.select('#legend');
    const colors = new Set(graph.nodes.flatMap(n => n.tags?.slice(0,1) || []));
    Array.from(colors).sort().forEach(tag => {
        const row = legend.append('div');
        row.append('span').style('background', tagColor(tag));
        row.append('b').style('font-weight', 500).text(tag);
    });
    var w = document.getElementById("graph").clientWidth;
    var h = document.getElementById("graph").clientHeight;
    var svg = d3.select("#graph").append("svg").attr("width", w).attr("height", h);
    arrowMarker(svg);
    // Zoom/pan via scroll wheel and drag on SVG background
    var viewport = svg.append("g");
    const terrain = viewport.append("g").style("pointer-events","none");
    const clusters = clusterHover(svg, viewport.append("g"));
    var zoomG = viewport.append("g");
    let autoFit = true;
    var zoom = d3.zoom().scaleExtent([0.01, 8]).on("zoom", e => {
        if (e.sourceEvent) autoFit = false;
        viewport.attr("transform", e.transform);
        clusters.zoom(e.transform.k,autoFit);
        zoomG.classed("overview", autoLabels && e.transform.k < 0.65);
    });
    zoom.on('end.cluster', e => clusters.refresh(e.sourceEvent));
    svg.call(zoom);
    const adj = Object.create(null);
    graph.nodes.forEach(n => adj[n.id] = []);
    graph.edges.forEach(e => { adj[e.source].push(e.target); adj[e.target].push(e.source); });
    const primary = n => clusterPath(n)[0];
    const sim = d3.forceSimulation(graph.nodes)
        .force("link", d3.forceLink(graph.edges).id(n => n.id)
            .distance(e => primary(e.source) === primary(e.target) ? 74 : 160)
            .strength(e => .32 / Math.min(adj[e.source.id].length,adj[e.target.id].length)))
        .force("charge", d3.forceManyBody().strength(-390))
        .force("center", d3.forceCenter(w/2,h/2))
        .force("x", d3.forceX(w/2).strength(.045))
        .force("y", d3.forceY(h/2).strength(.045))
        .force("collision", d3.forceCollide().radius(n => Math.max(31, Math.min(62, n.title.length * 3.4 + 5)) + adj[n.id].length))
        .force("cluster", groupTags);
    // Pull each page toward the centroid of each shared tag, without
    // adding synthetic edges or comparing every pair of pages.
    const children = clusterGroups(graph.nodes,1);
    const groups = new Map();
    graph.nodes.forEach(n => {
        n.parentTag = primary(n);
        n.childTag = clusterPath(n)[1];
        const tags = new Set((n.tags || []).map(t => t.toLowerCase()));
        if (n.parentTag) tags.add(n.parentTag);
        tags.forEach(tag => {
            if (!groups.has(tag)) groups.set(tag, []);
            groups.get(tag).push(n);
        });
    });
    function groupTags(alpha) {
        groups.forEach((pages,tag) => {
            if (pages.length < 2) return;
            const x = d3.mean(pages, n => n.x), y = d3.mean(pages, n => n.y);
            pages.forEach(n => {
                const pull = alpha * (n.parentTag === tag ? (children.has(n.childTag) ? .32 : .64) : .12 / n.tags.length);
                n.vx += (x - n.x) * pull;
                n.vy += (y - n.y) * pull;
            });
        });
        // Group children within their own parent, even if other parents reuse a tag.
        children.forEach(pages => {
            const x = d3.mean(pages,n => n.x), y = d3.mean(pages,n => n.y);
            for (const n of pages) {
                n.vx += (x-n.x)*alpha*.85;
                n.vy += (y-n.y)*alpha*.85;
            }
        });
    }
    // Limit synchronous work on large graphs. Finish settling on animation frames.
    const large = graph.nodes.length > 200;
    if (large) sim.alphaDecay(.075);
    sim.tick(large ? (graph.nodes.length > 1000 ? 6 : 18) : 100);
    function fitGraph() {
        if (!autoFit || !graph.nodes.length) return;
        const [x0,x1] = d3.extent(graph.nodes,n => n.x);
        const [y0,y1] = d3.extent(graph.nodes,n => n.y);
        const available = w - (w > 850 && !legend.node().hidden ? 190 : 0);
        const fit = Math.min(1.25, available/(x1-x0+240), h/(y1-y0+230));
        svg.call(zoom.transform,d3.zoomIdentity.translate(available/2,h/2).scale(fit).translate(-(x0+x1)/2,-(y0+y1)/2));
    }
    fitGraph();
    const pages = graph.nodes.filter(n => !n.stub);
    if (!large) drawTerrain(terrain,pages,false,clusters);
    let lastTerrain = performance.now();
    sim.on("end", () => {
        renderPositions();
        fitGraph();
        drawTerrain(terrain,pages,false,clusters);
    });
    var link = zoomG.selectAll("line").data(graph.edges).enter().append("line").attr("class", "link").attr("marker-end","url(#note-arrow)");
    const neighborOf = Object.create(null);
    graph.nodes.forEach(n => neighborOf[n.id] = new Set(adj[n.id]));
    const limit = document.getElementById('limit');
    const focus = new URLSearchParams(location.search).get('focus');
    var draggingNodeId = null;
    var node = zoomG.selectAll("g").data(graph.nodes).enter().append("g").attr("class", function(d) { return "node" + (d.stub ? " stub" : ""); })
        .call(d3.drag()
            .on("start", function(e) { autoFit = false; if (!e.active) sim.alphaTarget(0.3).restart(); e.subject.fx = e.subject.x; e.subject.fy = e.subject.y; draggingNodeId = e.subject.id; })
            .on("drag", function(e) { e.subject.fx = e.x; e.subject.fy = e.y; })
            .on("end", function(e) { if (!e.active) sim.alphaTarget(0); e.subject.fx = null; e.subject.fy = null; draggingNodeId = null; }))
        .on("mouseenter", function(event, d) {
            var nid = d.id;
            const count = Math.max(1,Math.min(100,Math.floor(+limit.value || 10)));
            const connected = new Set(rankRelated(d,pages,neighborOf,count).map(n => n.id));
            connected.add(nid);
            node.classed("hovered", function(n) { return n.id === nid; });
            node.classed("neighbor", function(n) { return n.id !== nid && connected.has(n.id); });
            node.classed("dimmed", function(n) { return !connected.has(n.id); });
            link.classed("dimmed", function(l) {
                var sid = l.source.id || l.source;
                var tid = l.target.id || l.target;
                return !connected.has(sid) || !connected.has(tid);
            });
            link.classed("connected", function(l) {
                var sid = l.source.id || l.source;
                var tid = l.target.id || l.target;
                return connected.has(sid) && connected.has(tid);
            });
        })
        .on("mouseleave", function(e, d) {
            if (draggingNodeId !== null) return;
            node.classed("hovered", false).classed("neighbor", false).classed("dimmed", false);
            link.classed("dimmed", false);
            link.classed("connected", false);
        })
        .on("click", function(event, d) { if (!d.stub) { sim.stop(); graph.nodes.forEach(function(n) { n.fx = n.x; n.fy = n.y; }); var _t = new URL("../" + d.path, window.location.href).href; if (window.top !== window.self) { window.top.location.href = _t; } else { window.location.href = _t; } } });
    var nodeRadius = %t;
    function radius(d) {
        return (d.symbol ? 11 : 8) + (nodeRadius ? adj[d.id].length * 0.75 : 0);
    }
    node.append("circle").attr("r", radius);
    decorateNodes(node);
    node.attr('data-preview', d => d.stub ? null : '../'+d.path);
    node.classed("focused", d => d.path === focus);
    node.append("text").attr("dy", d => radius(d) + 11).attr("text-anchor", "middle").text(d => d.title);
    const terrainInterval = large ? 400 : 180;
    let frame = 0;
    sim.on("tick", function() {
        // Batch SVG writes while large layouts settle, but always track the pointer.
        if (large && !draggingNodeId && ++frame %% (graph.nodes.length > 1000 ? 4 : 2)) return;
        renderPositions();
        if (performance.now()-lastTerrain > terrainInterval) {
            fitGraph();
            drawTerrain(terrain,pages,false,clusters);
            lastTerrain = performance.now();
        }
    });
    function renderPositions() {
        link.each(function(d) { arrowLine(this,d.source,d.target,radius(d.target)); });
        node.attr("transform", function(d) { return "translate(" + d.x + "," + d.y + ")"; });
    }
    renderPositions();
    </script>
</body>
</html>`
	data := fmt.Sprintf(html, cfg.SiteTheme, cfg.SiteName, previewCSS, graphScript(cfg)+"\n"+clustersJS, graphJSON, cfg.GraphNodeSizeByEdges)

	err := os.WriteFile(filepath.Join(graphDir, "index.html"), []byte(data), 0644)
	if err != nil {
		fmt.Printf("Error writing graph index.html: %v\n", err)
	}
}
