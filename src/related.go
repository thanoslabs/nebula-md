package main

import (
	"sort"
	"strings"
)

// Build inverted indexes once so each page visits only plausible matches.
type relatedIndex struct {
	arrows    map[GraphEdge]bool
	pages     map[string]GraphNode
	tags      map[string][]string
	neighbors map[string][]string
}

func newRelatedIndex(g *Graph) *relatedIndex {
	r := &relatedIndex{arrows: map[GraphEdge]bool{}, pages: map[string]GraphNode{}, tags: map[string][]string{}, neighbors: map[string][]string{}}
	for _, n := range g.Nodes {
		if n.Stub {
			continue
		}
		r.pages[n.ID] = n
		for tag := range uniqueTags(n.Tags) {
			r.tags[tag] = append(r.tags[tag], n.ID)
		}
	}
	for _, e := range g.Edges {
		r.arrows[e] = true
		r.neighbors[e.Source] = append(r.neighbors[e.Source], e.Target)
		r.neighbors[e.Target] = append(r.neighbors[e.Target], e.Source)
	}
	return r
}

func uniqueTags(tags []string) map[string]bool {
	set := make(map[string]bool, len(tags))
	for _, tag := range tags {
		set[strings.ToLower(tag)] = true
	}
	return set
}

// Keep the article's link lists intact. Only the diagram has a display budget.
func (r *relatedIndex) local(id string, pg *PageGraph, cfg SiteConfig) []GraphRef {
	limit := cfg.MaxNodes - 1
	refs := []GraphRef{}
	seen := map[string]bool{id: true}
	add := func(ref GraphRef) {
		ref.Incoming = r.arrows[GraphEdge{Source: ref.ID, Target: id}]
		if !ref.Inferred && !ref.Incoming && !r.arrows[GraphEdge{Source: id, Target: ref.ID}] {
			return
		}
		if !seen[ref.ID] && len(refs) < limit {
			seen[ref.ID] = true
			refs = append(refs, ref)
		}
	}
	for _, list := range [][]GraphRef{pg.Links, pg.Backlinks} {
		for _, ref := range list {
			add(ref)
		}
	}
	target := min(limit, cfg.RelatedPages)
	if len(refs) >= target {
		return refs
	}
	scores := map[string]int{}
	for _, direct := range r.neighbors[id] {
		for _, other := range r.neighbors[direct] {
			if scores[other] < 3 {
				scores[other]++
			}
		}
	}
	for tag := range uniqueTags(pg.Tags) {
		for _, other := range r.tags[tag] {
			scores[other] += 2
		}
	}
	direct := map[string]bool{}
	for _, other := range r.neighbors[id] {
		direct[other] = true
		scores[other] += 4
	}
	// Keep only the top K instead of sorting every page with a popular tag.
	best := []string{}
	k := target - len(refs)
	for other, score := range scores {
		if _, ok := r.pages[other]; !ok || seen[other] {
			continue
		}
		i := sort.Search(len(best), func(i int) bool {
			v := scores[best[i]]
			return score > v || score == v && other < best[i]
		})
		if i >= k {
			continue
		}
		best = append(best, "")
		copy(best[i+1:], best[i:])
		best[i] = other
		if len(best) > k {
			best = best[:k]
		}
	}
	for _, other := range best {
		n := r.pages[other]
		add(GraphRef{ID: other, NodeAppearance: n.NodeAppearance, Title: n.Title, Href: computeRelHref(id, other), Inferred: !direct[other]})
	}
	return refs
}
