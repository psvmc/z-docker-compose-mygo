package service

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"compose-studio/util"
)

// SetProjectName 设置 Compose 顶层项目名 name。
func SetProjectName(src, name string) (string, error) {
	name = strings.TrimSpace(name)
	return mutateCompose(src, func(root *yaml.Node) error {
		if name == "" {
			mapDelete(root, "name")
		} else {
			mapSet(root, "name", strNode(util.ComposeProjectName(name)))
		}
		return nil
	})
}

func validResourceKind(kind string) bool {
	switch kind {
	case "networks", "volumes", "configs", "secrets":
		return true
	}
	return false
}

// SetTopLevelResource 新增或修改顶层网络、卷等资源定义。
func SetTopLevelResource(src, kind, name, driver string, external, internal bool) (string, error) {
	if !validResourceKind(kind) {
		return "", util.NewError("KIND_INVALID", "不支持的资源类型："+kind, nil)
	}
	name = strings.TrimSpace(name)
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		group := mapEnsure(root, kind)
		node := mapGet(group, name)
		if node == nil || node.Kind != yaml.MappingNode {
			node = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		setOrDeleteStr(node, "driver", driver)
		setOrDeleteBool(node, "external", external)
		setOrDeleteBool(node, "internal", internal)
		if len(node.Content) == 0 {
			mapSet(group, name, nullNode())
		} else {
			mapSet(group, name, node)
		}
		return nil
	})
}

// RemoveTopLevelResource 删除顶层资源；若仍被服务引用则返回中文原因并拒绝删除。
func RemoveTopLevelResource(src, kind, name string) (string, error) {
	if !validResourceKind(kind) {
		return "", util.NewError("KIND_INVALID", "不支持的资源类型："+kind, nil)
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		users := referencingServices(root, kind, name)
		if len(users) > 0 {
			return util.NewError("RESOURCE_IN_USE",
				fmt.Sprintf("无法删除：资源“%s”仍被服务 %s 使用，请先解除相关服务的引用", name, strings.Join(users, "、")), nil)
		}
		group := mapGet(root, kind)
		if group != nil {
			mapDelete(group, name)
			if len(group.Content) == 0 {
				mapDelete(root, kind)
			}
		}
		return nil
	})
}

func referencingServices(root *yaml.Node, kind, target string) []string {
	out := []string{}
	svcs := mapGet(root, "services")
	if svcs == nil || svcs.Kind != yaml.MappingNode {
		return out
	}
	for i := 0; i+1 < len(svcs.Content); i += 2 {
		name := svcs.Content[i].Value
		svc := svcs.Content[i+1]
		if kind == "networks" {
			found := false
			for _, n := range nameList(mapGet(svc, "networks")) {
				if n == target {
					found = true
				}
			}
			if found {
				out = append(out, name)
			}
		} else if kind == "volumes" {
			for _, v := range volumeList(mapGet(svc, "volumes")) {
				src := strings.TrimSpace(strings.SplitN(v, ":", 3)[0])
				if src == target {
					out = append(out, name)
					break
				}
			}
		} else {
			refs := mapGet(svc, strings.TrimSuffix(kind, "s"))
			if hasRef(refs, target) {
				out = append(out, name)
			}
		}
	}
	return out
}

func hasRef(n *yaml.Node, target string) bool {
	if n == nil {
		return false
	}
	if n.Kind == yaml.SequenceNode {
		for _, c := range n.Content {
			if c.Kind == yaml.MappingNode && nodeString(mapGet(c, "source")) == target {
				return true
			}
		}
	}
	for _, name := range nameList(n) {
		if name == target {
			return true
		}
	}
	return false
}
