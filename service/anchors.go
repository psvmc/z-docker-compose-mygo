package service

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"compose-studio/model"
)

// collectYAMLAnchors records definitions and references before alias resolution.
func collectYAMLAnchors(root *yaml.Node) []model.YAMLAnchor {
	var anchors []model.YAMLAnchor
	byNode := make(map[*yaml.Node]int)
	var walk func(n *yaml.Node, path, service string)
	walk = func(n *yaml.Node, path, service string) {
		if n.Anchor != "" {
			definition, _ := anchorBody(n)
			byNode[n] = len(anchors)
			anchors = append(anchors, model.YAMLAnchor{
				Name: n.Anchor, Path: path, Line: n.Line,
				Column: n.Column, Definition: definition,
			})
		}
		switch n.Kind {
		case yaml.AliasNode:
			if idx, ok := byNode[n.Alias]; ok {
				anchors[idx].References = append(anchors[idx].References, model.YAMLAnchorReference{
					Path: path, Line: n.Line, Service: service,
				})
			}
		case yaml.MappingNode:
			for i := 0; i < len(n.Content); i += 2 {
				key := n.Content[i]
				childPath := key.Value
				if path != "" {
					childPath = path + "." + childPath
				}
				childService := service
				if path == "services" {
					childService = key.Value
				}
				walk(key, childPath, childService)
				walk(n.Content[i+1], childPath, childService)
			}
		case yaml.SequenceNode:
			for i, child := range n.Content {
				walk(child, path+"["+strconv.Itoa(i)+"]", service)
			}
		}
	}
	walk(root, "", "")
	return anchors
}

func anchorBody(n *yaml.Node) (string, error) {
	body := *n
	body.Anchor = ""
	return marshalYAML(&body)
}

// UpdateYAMLAnchor replaces an anchor's content in the original YAML document.
func UpdateYAMLAnchor(src string, anchor model.YAMLAnchor, body string) (string, error) {
	doc, err := parseDocument(src)
	if err != nil {
		return "", err
	}

	// Earlier anchor names let the YAML parser read aliases in the edited fragment.
	var fragment strings.Builder
	var preceding int
	var find func(*yaml.Node) *yaml.Node
	find = func(n *yaml.Node) *yaml.Node {
		if n.Anchor != "" {
			if n.Anchor == anchor.Name && n.Line == anchor.Line && n.Column == anchor.Column {
				return n
			}
			fmt.Fprintf(&fragment, "- &%s null\n", n.Anchor)
			preceding++
		}
		for _, child := range n.Content {
			if target := find(child); target != nil {
				return target
			}
		}
		return nil
	}
	target := find(doc)
	if target == nil {
		return "", fmt.Errorf("找不到锚点 &%s，请重新选择", anchor.Name)
	}
	current, err := anchorBody(target)
	if err != nil {
		return "", err
	}
	if current != anchor.Definition {
		return "", fmt.Errorf("锚点 &%s 已更新，请重新打开后编辑", anchor.Name)
	}
	if current == body {
		return src, nil
	}
	if strings.TrimSpace(body) == "" {
		return "", fmt.Errorf("请输入 YAML 内容，空映射可写为 {}，空值可写为 null")
	}

	fragment.WriteString("-\n")
	for line := range strings.Lines(body) {
		fragment.WriteString("  ")
		fragment.WriteString(line)
	}
	var edited yaml.Node
	if err := yaml.Unmarshal([]byte(fragment.String()), &edited); err != nil {
		return "", fmt.Errorf("锚点内容解析失败（以下行号比编辑区多 %d 行）：%w", preceding+1, err)
	}
	wrapper := docRoot(&edited)
	if wrapper.Kind != yaml.SequenceNode || len(wrapper.Content) != preceding+1 {
		return "", fmt.Errorf("请输入一个 YAML 值、映射或列表")
	}
	replacement := wrapper.Content[preceding]
	if replacement.Anchor != "" || replacement.Kind == yaml.AliasNode {
		return "", fmt.Errorf("请输入锚点的内容，可在映射或列表内部使用 & 定义和 * 引用")
	}
	replacement.Anchor = target.Anchor
	*target = *replacement

	next, err := marshalYAML(doc)
	if err != nil {
		return "", err
	}
	if p := ParseCompose(next); p.ParseErr != "" {
		return "", fmt.Errorf("更新锚点后的 Compose 配置无法解析：%s", p.ParseErr)
	}
	return next, nil
}
