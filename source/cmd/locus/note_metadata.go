package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"go.yaml.in/yaml/v3"
)

type noteMetadataField struct {
	label string
	value *yaml.Node
}

func noteMetadataFields(node *yaml.Node, top bool) []noteMetadataField {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	var fields []noteMetadataField
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if top {
				switch key {
				case "title", "summary", "icon":
					continue
				}
			}
			fields = append(fields, noteMetadataField{key, node.Content[i+1]})
		}
	case yaml.SequenceNode:
		if !top {
			for i, v := range node.Content {
				fields = append(fields, noteMetadataField{fmt.Sprintf("[%d]", i+1), v})
			}
		}
	}
	return fields
}

func noteMetadataScalar(node *yaml.Node) string {
	if node == nil {
		return "null"
	}
	switch node.Kind {
	case yaml.MappingNode:
		return "{}"
	case yaml.SequenceNode:
		return "[]"
	case yaml.AliasNode:
		return "*" + node.Value
	}
	if node.Tag == "!!null" {
		return "null"
	}
	return node.Value
}

// Summary and recursive YAML rows share one surface, as in note_metadata.rs.
func noteMetadataPanel(cx *core.Scope, summary string, node *yaml.Node, color core.Color) core.Node {
	fields := noteMetadataFields(node, true)
	if strings.TrimSpace(summary) == "" && len(fields) == 0 {
		return nil
	}
	colors := ui.ColorsOf(cx)
	var children []core.Node
	if strings.TrimSpace(summary) != "" {
		children = append(children, core.Text{
			Content: summary,
			Style: core.Style{
				Width:      core.Pct(100),
				MinWidth:   core.Pt(0),
				Padding:    core.Symmetric(8, 14),
				FontSize:   14,
				LineHeight: 21,
			},
			StyleFunc: ui.Colored(colors.Text),
		})
	}
	if len(fields) > 0 {
		children = append(children, core.View{
			Style: core.Style{
				Width:    core.Pct(100),
				MinWidth: core.Pt(0),
				Padding:  core.Symmetric(4, 0),
			},
			Children: noteMetadataList(cx, fields, 0),
		})
	}
	return core.View{
		TestID: "note-metadata",
		Style: core.Style{
			Width:        core.Pct(100),
			MinWidth:     core.Pt(0),
			CornerRadius: 8,
			Overflow:     core.Hidden,
			Background:   color,
		},
		Children: children,
	}
}

func noteMetadataList(cx *core.Scope, fields []noteMetadataField, depth int) []core.Node {
	colors := ui.ColorsOf(cx)
	maxRunes := 0
	for _, field := range fields {
		for _, line := range strings.Split(field.label, "\n") {
			if n := len([]rune(line)); n > maxRunes {
				maxRunes = n
			}
		}
	}
	labelWidth := core.Points(max(72, min(220, maxRunes*8+28)))
	rows := make([]core.Node, 0, len(fields))
	for _, field := range fields {
		var valueChildren []core.Node
		children := noteMetadataFields(field.value, false)
		if len(children) > 0 && depth < 32 {
			valueChildren = noteMetadataList(cx, children, depth+1)
		} else {
			valueChildren = []core.Node{core.Text{
				Content: noteMetadataScalar(field.value),
				Style: core.Style{
					Width:      core.Pct(100),
					MinWidth:   core.Pt(0),
					Padding:    core.Symmetric(2, 14),
					FontSize:   12,
					LineHeight: 18,
				},
				StyleFunc: ui.Colored(colors.Text),
			}}
		}
		rows = append(rows, core.View{
			Style: core.Style{
				Direction:  core.Row,
				Width:      core.Pct(100),
				MinWidth:   core.Pt(0),
				AlignItems: core.AlignStart,
			},
			Children: []core.Node{
				core.Text{
					Content: field.label,
					Style: core.Style{
						Width:      core.Pt(labelWidth),
						FlexShrink: core.NoShrink,
						Padding:    core.Symmetric(2, 14),
						FontSize:   12,
						FontWeight: ui.Medium,
						LineHeight: 18,
					},
					StyleFunc: ui.Colored(colors.Muted),
				},
				core.View{
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
					},
					Children: valueChildren,
				},
			},
		})
	}
	return rows
}
