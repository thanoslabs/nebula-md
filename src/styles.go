package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type TagStyle struct {
	Color  string `json:"color,omitempty"`
	Colour string `json:"colour,omitempty"`
	Symbol string `json:"symbol,omitempty"`
}

var hexColor = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
var colorLine = regexp.MustCompile(`(?m)^colou?r:[ \t]*([^\r\n]+)`)

func readStyles(dir string) (map[string]TagStyle, error) {
	styles := map[string]TagStyle{}
	data, err := os.ReadFile(filepath.Join(dir, "tag-styles.json"))
	if os.IsNotExist(err) {
		return styles, nil
	}
	if err != nil {
		return nil, err
	}
	var raw map[string]TagStyle
	if err = json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	for name, style := range raw {
		if style.Color == "" {
			style.Color = style.Colour
		}
		style.Colour = ""
		if (style.Color != "" && !hexColor.MatchString(style.Color)) || len([]rune(style.Symbol)) > 8 {
			return nil, fmt.Errorf("invalid colour or symbol for %q", name)
		}
		styles[strings.ToLower(name)] = style
	}
	return styles, nil
}

func nodeAppearance(data []byte, styles map[string]TagStyle) NodeAppearance {
	n := NodeAppearance{Tags: extractTags(data)}
	if len(n.Tags) > 0 {
		tag := strings.ToLower(n.Tags[0])
		style := styles[tag]
		parent, _, _ := strings.Cut(tag, "/")
		n.Color, n.Symbol = styles[parent].Color, style.Symbol
		if n.Symbol == "" {
			symbols := []rune("◆★▲✦●■✚✿⬟☀")
			var hash uint32
			for _, r := range tag {
				hash = 31*hash + uint32(r)
			}
			n.Symbol = string(symbols[hash%uint32(len(symbols))])
		}
	}
	if symbol := extractSymbol(data); symbol != "" {
		n.Symbol = symbol
	}
	if n.Symbol == "none" {
		n.Symbol = ""
	}
	if block := frontBlock.FindSubmatch(data); block != nil {
		if m := colorLine.FindSubmatch(block[1]); m != nil {
			color := strings.Trim(strings.TrimSpace(string(m[1])), "\"'")
			if hexColor.MatchString(color) {
				n.Color = color
			}
		}
	}
	return n
}

func styledUI(styles map[string]TagStyle) string {
	data, _ := json.Marshal(styles)
	return "const tagStyles = new Map(Object.entries(" + string(data) + " || {}));\n" + uiJS
}
