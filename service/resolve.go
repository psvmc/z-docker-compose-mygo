package service

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// composeResolver builds a read-only view for parsing and diagnostics.
// A nil cache entry marks a node still being resolved.
type composeResolver map[*yaml.Node]*yaml.Node

func (r composeResolver) resolve(n *yaml.Node) (*yaml.Node, error) {
	if n.Kind == yaml.ScalarNode {
		return n, nil
	}
	if resolved, ok := r[n]; ok {
		if resolved == nil {
			return nil, fmt.Errorf("第 %d 行：YAML 锚点存在循环引用", n.Line)
		}
		return resolved, nil
	}
	r[n] = nil
	resolved := *n
	switch n.Kind {
	case yaml.AliasNode:
		target, err := r.resolve(n.Alias)
		if err != nil {
			return nil, err
		}
		resolved = *target
		resolved.Line = n.Line
	case yaml.MappingNode:
		content, err := r.resolveMapping(n)
		if err != nil {
			return nil, err
		}
		resolved.Content = content
	case yaml.SequenceNode:
		resolved.Content = make([]*yaml.Node, len(n.Content))
		for i, child := range n.Content {
			value, err := r.resolve(child)
			if err != nil {
				return nil, err
			}
			resolved.Content[i] = value
		}
	}
	r[n] = &resolved
	return &resolved, nil
}

func (r composeResolver) resolveMapping(n *yaml.Node) ([]*yaml.Node, error) {
	content := make([]*yaml.Node, 0, len(n.Content))
	seen := make(map[string]bool)
	var merges []*yaml.Node
	for i := 0; i < len(n.Content); i += 2 {
		key, err := r.resolve(n.Content[i])
		if err != nil {
			return nil, err
		}
		value, err := r.resolve(n.Content[i+1])
		if err != nil {
			return nil, err
		}
		if key.ShortTag() == "!!merge" {
			if value.Kind == yaml.SequenceNode {
				merges = append(merges, value.Content...)
			} else {
				merges = append(merges, value)
			}
			continue
		}
		content = append(content, key, value)
		seen[key.Value] = true
	}

	// Explicit entries win. Within a merge sequence, earlier maps win.
	for _, merged := range merges {
		if merged.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("第 %d 行：YAML 合并键 << 必须引用映射或映射列表", merged.Line)
		}
		for i := 0; i < len(merged.Content); i += 2 {
			key := merged.Content[i]
			if !seen[key.Value] {
				content = append(content, key, merged.Content[i+1])
				seen[key.Value] = true
			}
		}
	}
	return content, nil
}
