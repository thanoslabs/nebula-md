package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config — adjust these to match your vault layout.
// NEBULA_INPUT and NEBULA_OUTPUT override these defaults.
var (
	SourceDir = getSourceDir()
	OutputDir = getOutputDir()
)

func getSourceDir() string {
	if v := os.Getenv("NEBULA_INPUT"); v != "" {
		return v
	}
	return "../vault"
}

func getOutputDir() string {
	if v := os.Getenv("NEBULA_OUTPUT"); v != "" {
		return v
	}
	return "../output"
}

// ignoredDirs holds directory names to skip during vault walks
var ignoredDirs []string

// linkExt is appended to internal page links/paths. Empty when clean URLs are
// enabled (NEBULA_CLEAN_URLS, the default); ".html" otherwise. Files on disk are
// always written with a .html extension regardless of this setting.
var linkExt = ".html"

func isIgnored(path string) bool {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for _, part := range parts {
		for _, ign := range ignoredDirs {
			if part == ign {
				return true
			}
		}
	}
	return false
}

// SiteConfig holds site-level configuration from .env or environment variables.
type SiteConfig struct {
	MaxNodes, RelatedPages int
	Contours, AutoLabels   bool
	TagStyles              map[string]TagStyle
	SiteName               string   // displayed in header
	SiteTheme              string   // "dark" or "light"
	IgnoredDirs            []string // directory names to skip during vault walk
	GraphNodeSizeByEdges   bool     // size graph nodes by edge count
	ShowLinks              bool     // show links/backlinks sidebar section
	FeatureAutoFolderMOC   bool     // auto-add sibling links to folder index pages
	CleanURLs              bool     // emit extensionless internal links (requires host that serves /foo as foo.html, e.g. GitHub Pages)
}

// readConfig reads site configuration from .env and environment variables.
// Environment variables (NEBULA_SITE_NAME, NEBULA_SITE_THEME) override .env file values.
func readConfig() SiteConfig {
	cfg := SiteConfig{MaxNodes: 12, RelatedPages: 8, Contours: true, AutoLabels: true, SiteName: "Nebula", SiteTheme: "dark", GraphNodeSizeByEdges: true, CleanURLs: true}
	for _, envPath := range []string{".env", "../.env", "../../.env"} {
		if _, err := os.Stat(envPath); err == nil {
			if data, err := os.ReadFile(envPath); err == nil {
				for _, line := range strings.Split(string(data), "\n") {
					line = strings.TrimSpace(line)
					if line == "" || strings.HasPrefix(line, "#") {
						continue
					}
					eq := strings.Index(line, "=")
					if eq <= 0 {
						continue
					}
					key := strings.TrimSpace(line[:eq])
					val := strings.TrimSpace(line[eq+1:])
					if len(val) >= 2 {
						if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
							val = val[1 : len(val)-1]
						}
					}
					cfg.graphOption(key, val)
					if key == "NEBULA_SITE_NAME" {
						cfg.SiteName = val
					} else if key == "NEBULA_SITE_THEME" && (val == "light" || val == "dark") {
						cfg.SiteTheme = val
					} else if key == "NEBULA_GRAPH_NODE_SIZE_BY_EDGES" {
						cfg.GraphNodeSizeByEdges = val == "true" || val == "1" || val == "yes"
					} else if key == "NEBULA_SHOW_LINKS" {
						cfg.ShowLinks = val == "true" || val == "1" || val == "yes"
					} else if key == "NEBULA_FEATURE_AUTO_FOLDER_MOC" {
						cfg.FeatureAutoFolderMOC = val == "true" || val == "1" || val == "yes"
					} else if key == "NEBULA_CLEAN_URLS" {
						cfg.CleanURLs = !(val == "false" || val == "0" || val == "no")
					}
				}
			}
			break
		}
	}
	if v := os.Getenv("NEBULA_SITE_NAME"); v != "" {
		cfg.SiteName = v
	}
	if v := os.Getenv("NEBULA_SITE_THEME"); v == "light" || v == "dark" {
		cfg.SiteTheme = v
	}
	// Parse ignored directories (comma-separated)
	if v := os.Getenv("NEBULA_IGNORED_DIRS"); v != "" {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				cfg.IgnoredDirs = append(cfg.IgnoredDirs, part)
			}
		}
	}
	// Parse boolean flags
	if v := os.Getenv("NEBULA_GRAPH_NODE_SIZE_BY_EDGES"); v != "" {
		cfg.GraphNodeSizeByEdges = v == "true" || v == "1" || v == "yes"
	}
	if v := os.Getenv("NEBULA_SHOW_LINKS"); v != "" {
		cfg.ShowLinks = v == "true" || v == "1" || v == "yes"
	}
	if v := os.Getenv("NEBULA_FEATURE_AUTO_FOLDER_MOC"); v != "" {
		cfg.FeatureAutoFolderMOC = v == "true" || v == "1" || v == "yes"
	}
	if v := os.Getenv("NEBULA_CLEAN_URLS"); v != "" {
		cfg.CleanURLs = !(v == "false" || v == "0" || v == "no")
	}
	for _, key := range []string{"NEBULA_LOCAL_GRAPH_MAX_NODES", "NEBULA_RELATED_PAGES", "NEBULA_GRAPH_CONTOURS", "NEBULA_GRAPH_LABELS_AUTO_HIDE"} {
		if v := os.Getenv(key); v != "" {
			cfg.graphOption(key, v)
		}
	}
	return cfg
}

func (cfg *SiteConfig) graphOption(key, value string) {
	n, err := strconv.Atoi(value)
	enabled := value != "false" && value != "0" && value != "no"
	switch key {
	case "NEBULA_LOCAL_GRAPH_MAX_NODES":
		if err == nil && n >= 1 {
			cfg.MaxNodes = n
		}
	case "NEBULA_RELATED_PAGES":
		if err == nil && n >= 0 {
			cfg.RelatedPages = n
		}
	case "NEBULA_GRAPH_CONTOURS":
		cfg.Contours = enabled
	case "NEBULA_GRAPH_LABELS_AUTO_HIDE":
		cfg.AutoLabels = enabled
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := os.Stat(SourceDir); os.IsNotExist(err) {
		return fmt.Errorf("source directory %q not found", SourceDir)
	}

	if err := os.MkdirAll(OutputDir, 0755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}

	graphDir := filepath.Join(OutputDir, "graph")
	if err := os.MkdirAll(graphDir, 0755); err != nil {
		return fmt.Errorf("creating graph dir: %w", err)
	}

	fmt.Println("Building Nebula Site...")

	siteCfg := readConfig()
	fmt.Printf("Config: site_name=%q theme=%q clean_urls=%v\n", siteCfg.SiteName, siteCfg.SiteTheme, siteCfg.CleanURLs)
	ignoredDirs = siteCfg.IgnoredDirs
	if siteCfg.CleanURLs {
		linkExt = ""
	}

	// Build full vault graph (computes all pages, edges, writes backlinks.json)
	styles, err := readStyles(SourceDir)
	if err != nil {
		return fmt.Errorf("reading tag-styles.json: %w", err)
	}
	siteCfg.TagStyles = styles
	graph, backlinksMap, pageTitles, err := buildGraph(SourceDir, styles)
	if err != nil {
		return fmt.Errorf("building graph: %w", err)
	}

	backlinksJSON, _ := json.Marshal(backlinksMap)
	if err := os.WriteFile(filepath.Join(OutputDir, "backlinks.json"), backlinksJSON, 0644); err != nil {
		return err
	}
	fmt.Printf("Graph: %d nodes, %d edges\n", len(graph.Nodes), len(graph.Edges))

	// Load the set of all existing pages for stub detection
	existingPages := make(map[string]bool)
	for _, node := range graph.Nodes {
		if !node.Stub {
			existingPages[node.ID] = true
		}
	}

	// Build navigation tree for left sidebar
	navTree := buildNavTree(SourceDir)
	navTreeJSON, _ := json.Marshal(navTree)
	if err := writeAssets(siteCfg, navTreeJSON); err != nil {
		return err
	}

	// Build folder siblings map if feature flag is enabled
	var folderSiblings map[string][]string
	if siteCfg.FeatureAutoFolderMOC {
		folderSiblings = buildFolderSiblings(graph.Nodes)
		// Add sibling edges to global graph
		for indexID, sibs := range folderSiblings {
			for _, sib := range sibs {
				graph.Edges = append(graph.Edges, GraphEdge{Source: indexID, Target: sib})
			}
		}

	}

	// Preserve all source links in articles and backlinks before projecting the graph.
	beforeDedupe := len(graph.Edges)
	graph.Edges = dagEdges(graph.Edges)
	graphJSON, err := json.Marshal(graph)
	if err != nil {
		return err
	}
	related := newRelatedIndex(graph)
	if err := os.WriteFile(filepath.Join(OutputDir, "graph.json"), graphJSON, 0644); err != nil {
		return fmt.Errorf("writing graph.json: %w", err)
	}
	fmt.Printf("DAG edges: %d (from %d source links)\n", len(graph.Edges), beforeDedupe)

	appearance := make(map[string]NodeAppearance)
	for _, n := range graph.Nodes {
		appearance[n.ID] = n.NodeAppearance
	}
	parser := NewMarkdownParser()

	// Walk the vault and generate HTML for each markdown file
	err = filepath.Walk(SourceDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !strings.HasSuffix(path, ".md") || isIgnored(path) {
			return nil
		}

		relPath, _ := filepath.Rel(SourceDir, path)

		// Read raw content for date extraction before ProcessFile strips frontmatter
		rawContent, _ := os.ReadFile(path)

		date := extractDate(rawContent)

		title, htmlBody, linkTargets, linkHrefs, err := parser.ProcessFile(path, relPath)
		if err != nil {
			fmt.Printf("Error processing %s: %v\n", path, err)
			return nil
		}

		readingTime := computeReadingTime(htmlBody)

		pageID := filepath.Join(filepath.Dir(relPath), toHTMLName(relPath))
		outputSubdir := filepath.Join(OutputDir, filepath.Dir(relPath))
		if merr := os.MkdirAll(outputSubdir, 0755); merr != nil {
			return merr
		}

		// Build per-page graph data
		pageGraph := buildPageGraph(pageID, linkTargets, linkHrefs, backlinksMap, existingPages, pageTitles, folderSiblings, appearance)
		pageGraph.Local = related.local(pageID, pageGraph, siteCfg)
		pageGraph.CurrentHref = pageID + linkExt
		pageGraph.TableOfContents = extractTOC(htmlBody)
		pageGraph.Date = date
		pageGraph.ReadingTime = readingTime

		// Write HTML page
		outputFile := filepath.Join(OutputDir, pageID+".html")
		html := generateHTMLTemplate(title, string(htmlBody), relPath, pageGraph, siteCfg)
		if werr := os.WriteFile(outputFile, []byte(html), 0644); werr != nil {
			return werr
		}
		fmt.Printf("Generated: %s\n", outputFile)

		return nil
	})
	if err != nil {
		return fmt.Errorf("walking vault: %w", err)
	}

	// Generate stub pages for dead link targets
	stubCount := 0
	for _, node := range graph.Nodes {
		if node.Stub {
			stubFile := filepath.Join(OutputDir, node.ID+".html")
			if err := os.WriteFile(stubFile, []byte(generateStubHTML(node.ID)), 0644); err != nil {
				return err
			}
			fmt.Printf("Stubbed: %s\n", stubFile)
			stubCount++
		}
	}
	if stubCount > 0 {
		fmt.Printf("Generated %d stub pages\n", stubCount)
	}

	// Build and write search index
	searchIndex := buildSearchIndex(SourceDir)
	searchJSON, _ := json.Marshal(searchIndex)
	if err := os.WriteFile(filepath.Join(OutputDir, "search.json"), searchJSON, 0644); err != nil {
		return fmt.Errorf("writing search.json: %w", err)
	}
	fmt.Printf("Search index: %d pages\n", len(searchIndex))

	writeGraphViewer(graphDir, graphJSON, siteCfg)

	mapPins := buildMapPins(SourceDir)
	if len(mapPins) > 0 {
		if err := writeMapViewer(OutputDir, mapPins, siteCfg.SiteTheme, siteCfg.SiteName); err != nil {
			return fmt.Errorf("writing map viewer: %w", err)
		}
		fmt.Printf("Map: %d pins\n", len(mapPins))
	}
	fmt.Println("Build complete.")
	return nil
}

// buildFolderSiblings builds a map: folder index pageID -> all sibling pageIDs in that folder (excl. index itself).
// e.g. recipes/index -> [recipes/chicken, recipes/beef, ...]
func buildFolderSiblings(nodes []GraphNode) map[string][]string {
	// First pass: group pages by their folder
	folderPages := make(map[string][]string) // folderDir -> [pageIDs]
	for _, n := range nodes {
		if n.Stub {
			continue
		}
		dir := filepath.Dir(n.ID)
		if dir == "." {
			dir = ""
		}
		folderPages[dir] = append(folderPages[dir], n.ID)
	}

	// Second pass: for each folder with an index, siblings = all non-index pages in that folder
	siblings := make(map[string][]string)
	for _, pages := range folderPages {
		var indexID string
		var nonIndex []string
		for _, p := range pages {
			if toHTMLName(p) == "index" {
				indexID = p
			} else {
				nonIndex = append(nonIndex, p)
			}
		}
		if indexID != "" && len(nonIndex) > 0 {
			siblings[indexID] = nonIndex
		}
	}
	return siblings
}

// buildPageGraph builds the per-page graph data for a given page:
// - Links: pages this page wiki-links to (plus sibling folder pages for folder indexes)
// - Backlinks: pages that link to this page
func buildPageGraph(pageID string, linkTargets []string, linkHrefs []string, backlinksMap map[string][]string, existingPages map[string]bool, pageTitles map[string]string, folderSiblings map[string][]string, appearance map[string]NodeAppearance) *PageGraph {
	pg := &PageGraph{Links: []GraphRef{}, Backlinks: []GraphRef{}, NodeAppearance: appearance[pageID]}

	// Build Links — use linkHrefs (computed relative hrefs) not bare target paths
	for i, target := range linkTargets {
		href := target + linkExt // fallback
		if i < len(linkHrefs) {
			href = linkHrefs[i] + linkExt
		}
		title := toHTMLName(target)
		if t, ok := pageTitles[target]; ok && t != "" {
			title = t
		}
		if title == "index" {
			parts := strings.Split(target, "/")
			if len(parts) > 1 {
				title = parts[len(parts)-2]
			}
		}
		pg.Links = append(pg.Links, GraphRef{ID: target, NodeAppearance: appearance[target],
			Title: title,
			Href:  href,
			Stub:  !existingPages[target],
		})
	}

	// For folder index pages, add links to all sibling pages in the same folder
	if sibs, ok := folderSiblings[pageID]; ok {
		for _, sib := range sibs {
			title := toHTMLName(sib)
			if t, ok := pageTitles[sib]; ok && t != "" {
				title = t
			}
			pg.Links = append(pg.Links, GraphRef{ID: sib, NodeAppearance: appearance[sib],
				Title: title,
				Href:  computeRelHref(pageID, sib),
				Stub:  false,
			})
		}
	}

	// Build Backlinks — compute relative hrefs from this page's directory
	for _, source := range backlinksMap[pageID] {
		title := toHTMLName(source)
		if t, ok := pageTitles[source]; ok && t != "" {
			title = t
		}
		// If source is an index page, use folder name
		if title == "index" {
			parts := strings.Split(source, "/")
			if len(parts) > 1 {
				title = parts[len(parts)-2]
			}
		}
		pg.Backlinks = append(pg.Backlinks, GraphRef{ID: source, NodeAppearance: appearance[source],
			Title: title,
			Href:  computeRelHref(pageID, source),
			Stub:  !existingPages[source],
		})
	}

	return pg
}
