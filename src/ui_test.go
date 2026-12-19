package main

import (
	"strings"
	"testing"
)

func TestGraphAppearance(t *testing.T) {
	data := []byte("---\ntags: [keyboards, hardware]\nsymbol: \"⌨\"\n---\nsymbol: X")
	style := NodeAppearance{Tags: extractTags(data), Symbol: extractSymbol(data)}
	if style.Symbol != "⌨" || strings.Join(style.Tags, ",") != "keyboards,hardware" || extractSymbol([]byte("symbol: X")) != "" {
		t.Fatal(style)
	}
	pg := buildPageGraph("home", []string{"note"}, []string{"note.html"}, map[string][]string{"home": {"note"}}, map[string]bool{"note": true}, nil, nil, map[string]NodeAppearance{"note": style})
	if pg.Links[0].Symbol != "⌨" || pg.Backlinks[0].Tags[0] != "keyboards" {
		t.Fatal(pg)
	}
	if !strings.Contains(string(injectGraphEmbeds([]byte(graphEmbedSentinel), "../")), "../graph/index.html?embed=1") {
		t.Fatal("expected embedded 2D graph")
	}
}

func TestFirstTagStyles(t *testing.T) {
	styles := map[string]TagStyle{"keys": {Color: "#fff", Symbol: "⌨"}, "other": {Color: "#abc", Symbol: "X"}}
	for _, tc := range []struct{ extra, color, symbol string }{
		{"", "#fff", "⌨"},
		{"symbol: ★", "#fff", "★"},
		{"colour: '#123456'", "#123456", "⌨"},
		{"color: red; invalid", "#fff", "⌨"},
		{"symbol: none", "#fff", ""},
	} {
		n := nodeAppearance([]byte("---\ntags: [Keys, other]\n"+tc.extra+"\n---"), styles)
		if n.Color != tc.color || n.Symbol != tc.symbol {
			t.Errorf("%q: %+v", tc.extra, n)
		}
	}
	a := nodeAppearance([]byte("---\ntags: [keys]\n---"), nil)
	b := nodeAppearance([]byte("---\ntags: [KEYS, other]\n---"), nil)
	if a.Symbol == "" || a.Symbol != b.Symbol {
		t.Fatal(a, b)
	}
}

func TestLocalBudget(t *testing.T) {
	g := &Graph{Nodes: []GraphNode{{ID: "folder/a"}, {ID: "b"}, {ID: "c", NodeAppearance: NodeAppearance{Tags: []string{"KEYS"}}}, {ID: "d"}, {ID: "stub", Stub: true}},
		Edges: []GraphEdge{{Source: "folder/a", Target: "b"}, {Source: "b", Target: "d"}, {Source: "b", Target: "stub"}}}
	r := newRelatedIndex(g)
	pg := &PageGraph{NodeAppearance: NodeAppearance{Tags: []string{"keys"}}, Links: []GraphRef{{ID: "b"}}, Backlinks: []GraphRef{{ID: "b"}}}
	cfg := SiteConfig{MaxNodes: 12, RelatedPages: 8}
	got := r.local("folder/a", pg, cfg)
	if len(got) != 3 || got[0].ID != "b" || got[1].ID != "c" || got[1].Href != "../c"+linkExt || !got[1].Inferred || got[2].ID != "d" {
		t.Fatal(got)
	}
	cfg.MaxNodes = 2
	if got := r.local("folder/a", pg, cfg); len(got) != 1 || got[0].ID != "b" {
		t.Fatal(got)
	}
	cfg.MaxNodes = 12
	cfg.RelatedPages = 0
	if got := r.local("folder/a", pg, cfg); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestSharedAssets(t *testing.T) {
	pg := &PageGraph{CurrentHref: "blog/post.html", Local: []GraphRef{}}
	page := generateHTMLTemplate("Post", "hello", "blog/post.md", pg, SiteConfig{})
	for _, asset := range []string{"../graph/site.css", "../graph/site.js", "../graph/nav.js"} {
		if !strings.Contains(page, asset) {
			t.Fatal(asset)
		}
	}
	if strings.Contains(page, "%!") || strings.Contains(localJS, "graph.json") || strings.Contains(page, "window.navTree =") {
		t.Fatal("bad page payload")
	}
}

func TestDAG(t *testing.T) {
	edges := []GraphEdge{{"c", "a"}, {"a", "b"}, {"a", "b"}, {"b", "c"}, {"a", "a"}, {"b", "a"}, {"d", "e"}, {"a", "c"}}
	got := dagEdges(edges)
	want := []GraphEdge{{"d", "e"}, {"a", "b"}, {"b", "c"}, {"a", "c"}}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i, e := range got {
		if e != want[i] {
			t.Fatal(got)
		}
	}
	idx := newRelatedIndex(&Graph{Edges: got})
	pg := &PageGraph{Links: []GraphRef{{ID: "a"}, {ID: "c"}}}
	local := idx.local("b", pg, SiteConfig{MaxNodes: 12})
	if len(local) != 2 || !local[0].Incoming || local[1].Incoming {
		t.Fatal(local)
	}
}

func TestSubgroupColour(t *testing.T) {
	styles := map[string]TagStyle{"food": {Color: "#ef786f"}}
	for _, tags := range []string{"food, recipes", "Food/reviews"} {
		data := "---\ntags: [" + tags + "]\n"
		if n := nodeAppearance([]byte(data+"---"), styles); n.Color != "#ef786f" {
			t.Fatal(n)
		}
		if n := nodeAppearance([]byte(data+"colour: \"#012345\"\n---"), styles); n.Color != "#012345" {
			t.Fatal(n)
		}
	}
}

func TestSharedGraphSearchDialog(t *testing.T) {
	page := generateHTMLTemplate("Post", "hello", "blog/post.md", &PageGraph{CurrentHref: "blog/post.html"}, SiteConfig{})
	if strings.Count(page, "<dialog ") != 1 || strings.Contains(page, "full-graph-overlay") {
		t.Fatal("expected a single explorer dialog")
	}
	start := strings.Index(page, "<dialog ")
	end := strings.Index(page, "</dialog>")
	if end < start {
		t.Fatal("unclosed dialog")
	}
	for _, id := range []string{"search-input", "search-results", "graph-iframe"} {
		if !strings.Contains(page[start:end], `id="`+id+`"`) {
			t.Errorf("missing %s in explorer", id)
		}
	}
}
