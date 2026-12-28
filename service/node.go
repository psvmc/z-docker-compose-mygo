package service

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"compose-studio/model"
	"compose-studio/util"
)

func parseDocument(src string) (*yaml.Node, error) {
	doc := &yaml.Node{}
	if strings.TrimSpace(src) != "" {
		if err := yaml.Unmarshal([]byte(src), doc); err != nil {
			return nil, util.NewError("YAML_SYNTAX", "Compose YAML 语法有误，请检查缩进或括号", err)
		}
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		doc = &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{root}}
	}
	return doc, nil
}

func docRoot(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	return doc
}

func marshalRoot(doc *yaml.Node) (string, error) {
	out, err := marshalYAML(doc)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out) + "\n", nil
}

func marshalYAML(n *yaml.Node) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return "", util.WrapError(err, "无法生成 YAML 文本")
	}
	_ = enc.Close()
	return buf.String(), nil
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func mapSet(m *yaml.Node, key string, val *yaml.Node) {
	if m.Kind != yaml.MappingNode {
		m.Kind = yaml.MappingNode
		m.Tag = "!!map"
		m.Content = nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = val
			return
		}
	}
	k := strNode(key)
	k.Style = 0
	m.Content = append(m.Content, k, val)
}

func mapDelete(m *yaml.Node, key string) {
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

func mapEnsure(m *yaml.Node, key string) *yaml.Node {
	if v := mapGet(m, key); v != nil && v.Kind == yaml.MappingNode {
		return v
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	mapSet(m, key, v)
	return v
}

func strNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

func intNode(n int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(n)}
}

func boolNode(b bool) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(b)}
}

func nullNode() *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
}

func seqNode(items []*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: items}
}

func seqStrings(items []string) *yaml.Node {
	clean := make([]string, 0, len(items))
	for _, s := range items {
		if s = strings.TrimSpace(s); s != "" {
			clean = append(clean, s)
		}
	}
	out := make([]*yaml.Node, 0, len(clean))
	for _, s := range clean {
		out = append(out, strNode(s))
	}
	return seqNode(out)
}

func setOrDeleteStr(m *yaml.Node, key, val string) {
	val = strings.TrimSpace(val)
	if val == "" {
		mapDelete(m, key)
		return
	}
	mapSet(m, key, strNode(val))
}

func setOrDeleteBool(m *yaml.Node, key string, val bool) {
	if !val {
		mapDelete(m, key)
		return
	}
	mapSet(m, key, boolNode(true))
}

func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, child := range n.Content {
		c.Content[i] = cloneNode(child)
	}
	return &c
}

func nodeString(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	if n.Kind == yaml.SequenceNode {
		parts := make([]string, 0, len(n.Content))
		for _, c := range n.Content {
			parts = append(parts, nodeString(c))
		}
		return strings.Join(parts, " ")
	}
	out, _ := yaml.Marshal(n)
	return strings.TrimSpace(string(out))
}

func commandString(n *yaml.Node) string {
	if n != nil && n.Kind == yaml.SequenceNode {
		parts := make([]string, 0, len(n.Content))
		for _, c := range n.Content {
			parts = append(parts, nodeString(c))
		}
		return strings.Join(parts, " ")
	}
	return nodeString(n)
}

func intValue(n *yaml.Node, fallback int) int {
	if n == nil {
		return fallback
	}
	v, err := strconv.Atoi(strings.TrimSpace(n.Value))
	if err != nil {
		return fallback
	}
	return v
}

func boolValue(n *yaml.Node) bool {
	if n == nil {
		return false
	}
	return n.Value == "true" || n.Value == "yes" || n.Value == "on" || n.Value == "1"
}

func stringList(n *yaml.Node) []string {
	out := []string{}
	if n == nil {
		return out
	}
	if n.Kind == yaml.SequenceNode {
		for _, c := range n.Content {
			if s := nodeString(c); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

func nameList(n *yaml.Node) []string {
	out := []string{}
	if n == nil {
		return out
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if s := nodeString(c); s != "" {
				out = append(out, s)
			}
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			out = append(out, n.Content[i].Value)
		}
	case yaml.ScalarNode:
		if n.Value != "" {
			out = append(out, n.Value)
		}
	}
	return out
}

func portString(n *yaml.Node) string {
	if n.Kind != yaml.MappingNode {
		return nodeString(n)
	}
	pub := nodeString(mapGet(n, "published"))
	target := nodeString(mapGet(n, "target"))
	host := nodeString(mapGet(n, "host_ip"))
	proto := nodeString(mapGet(n, "protocol"))
	s := target
	if pub != "" {
		s = pub + ":" + target
	}
	if host != "" {
		s = host + ":" + s
	}
	if proto != "" && proto != "tcp" {
		s += "/" + proto
	}
	return s
}

func volumeString(n *yaml.Node) string {
	if n.Kind != yaml.MappingNode {
		return nodeString(n)
	}
	src := nodeString(mapGet(n, "source"))
	target := nodeString(mapGet(n, "target"))
	s := target
	if src != "" {
		s = src + ":" + target
	}
	if boolValue(mapGet(n, "read_only")) {
		s += ":ro"
	}
	return s
}

func portList(n *yaml.Node) []string {
	out := []string{}
	if n == nil || n.Kind != yaml.SequenceNode {
		return out
	}
	for _, c := range n.Content {
		if s := portString(c); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func volumeList(n *yaml.Node) []string {
	out := []string{}
	if n == nil || n.Kind != yaml.SequenceNode {
		return out
	}
	for _, c := range n.Content {
		if s := volumeString(c); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func kvList(n *yaml.Node) []model.KV {
	out := []model.KV{}
	if n == nil {
		return out
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			v := n.Content[i+1]
			if v.Tag == "!!null" {
				out = append(out, model.KV{Key: n.Content[i].Value, HasValue: false})
			} else {
				out = append(out, model.KV{Key: n.Content[i].Value, Value: nodeString(v), HasValue: true})
			}
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			s := nodeString(c)
			if k, v, ok := strings.Cut(s, "="); ok {
				out = append(out, model.KV{Key: k, Value: v, HasValue: true})
			} else if s != "" {
				out = append(out, model.KV{Key: s, HasValue: false})
			}
		}
	}
	return out
}

func kvMapNode(items []model.KV) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, kv := range items {
		key := strings.TrimSpace(kv.Key)
		if key == "" {
			continue
		}
		if kv.HasValue {
			mapSet(m, key, strNode(kv.Value))
		} else {
			mapSet(m, key, nullNode())
		}
	}
	return m
}

func buildString(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	ctx := nodeString(mapGet(n, "context"))
	df := nodeString(mapGet(n, "dockerfile"))
	if df != "" {
		return fmt.Sprintf("%s (dockerfile: %s)", ctx, df)
	}
	return ctx
}

func healthcheckOf(n *yaml.Node) model.Healthcheck {
	hc := model.Healthcheck{}
	if n == nil || n.Kind != yaml.MappingNode {
		return hc
	}
	hc.Defined = true
	hc.Disable = boolValue(mapGet(n, "disable"))
	test := mapGet(n, "test")
	if test != nil && test.Kind == yaml.SequenceNode {
		parts := make([]string, 0, len(test.Content))
		for _, c := range test.Content {
			parts = append(parts, nodeString(c))
		}
		hc.Test = strings.Join(parts, " ")
	} else {
		hc.Test = nodeString(test)
	}
	hc.Interval = nodeString(mapGet(n, "interval"))
	hc.Timeout = nodeString(mapGet(n, "timeout"))
	hc.StartPeriod = nodeString(mapGet(n, "start_period"))
	hc.Retries = intValue(mapGet(n, "retries"), 3)
	return hc
}

func parseYAMLNode(src string) (*yaml.Node, error) {
	doc, err := parseDocument(src)
	if err != nil {
		return nil, err
	}
	return docRoot(doc), nil
}
