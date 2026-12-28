package service

import (
	"strings"

	"gopkg.in/yaml.v3"

	"compose-studio/model"
)

// ParseCompose 将 Docker Compose YAML 解析为图形界面使用的结构化项目。
// 解析失败时返回错误详情，但不丢失原文本。
func ParseCompose(src string) model.Project {
	p := model.Project{Services: []model.Service{}}
	if strings.TrimSpace(src) == "" {
		p.ParseErr = "文档内容为空"
		return p
	}
	doc := &yaml.Node{}
	if err := yaml.Unmarshal([]byte(src), doc); err != nil {
		p.ParseErr = err.Error()
		return p
	}
	if len(doc.Content) == 0 {
		p.ParseErr = "文档为空，请添加 services 配置"
		return p
	}
	root := docRoot(doc)
	if root.Kind != yaml.MappingNode {
		p.ParseErr = "Compose 根节点必须是键值映射（mapping）"
		return p
	}
	p.Anchors = collectYAMLAnchors(root)
	resolved, err := make(composeResolver).resolve(root)
	if err != nil {
		p.ParseErr = err.Error()
		return p
	}
	root = resolved
	p.Name = nodeString(mapGet(root, "name"))
	p.Version = nodeString(mapGet(root, "version"))
	p.Networks = parseResources(mapGet(root, "networks"))
	p.Volumes = parseResources(mapGet(root, "volumes"))
	p.Configs = parseResources(mapGet(root, "configs"))
	p.Secrets = parseResources(mapGet(root, "secrets"))
	svcs := mapGet(root, "services")
	if svcs == nil {
		p.ParseErr = "缺少 services 顶层配置节"
		return p
	}
	if svcs.Kind != yaml.MappingNode {
		p.ParseErr = "services 必须是键值映射结构"
		return p
	}
	for i := 0; i+1 < len(svcs.Content); i += 2 {
		name := svcs.Content[i].Value
		node := svcs.Content[i+1]
		if node.Kind != yaml.MappingNode {
			p.ParseErr = "服务 " + name + " 的配置必须是键值映射"
			continue
		}
		p.Services = append(p.Services, parseService(name, node))
	}
	return p
}

func parseService(name string, n *yaml.Node) model.Service {
	s := model.Service{
		Name:          name,
		Line:          n.Line,
		Image:         nodeString(mapGet(n, "image")),
		Build:         buildString(mapGet(n, "build")),
		HasBuild:      mapGet(n, "build") != nil,
		ContainerName: nodeString(mapGet(n, "container_name")),
		Hostname:      nodeString(mapGet(n, "hostname")),
		Restart:       nodeString(mapGet(n, "restart")),
		Command:       commandString(mapGet(n, "command")),
		Entrypoint:    commandString(mapGet(n, "entrypoint")),
		WorkingDir:    nodeString(mapGet(n, "working_dir")),
		User:          nodeString(mapGet(n, "user")),
		StopGrace:     nodeString(mapGet(n, "stop_grace_period")),
		NetworkMode:   nodeString(mapGet(n, "network_mode")),
		Privileged:    boolValue(mapGet(n, "privileged")),
		ReadOnly:      boolValue(mapGet(n, "read_only")),
		Init:          boolValue(mapGet(n, "init")),
		StdinOpen:     boolValue(mapGet(n, "stdin_open")),
		TTY:           boolValue(mapGet(n, "tty")),
		Scale:         1,
		Ports:         portList(mapGet(n, "ports")),
		Expose:        stringList(mapGet(n, "expose")),
		Environment:   kvList(mapGet(n, "environment")),
		Volumes:       volumeList(mapGet(n, "volumes")),
		Networks:      nameList(mapGet(n, "networks")),
		DependsOn:     nameList(mapGet(n, "depends_on")),
		Labels:        kvList(mapGet(n, "labels")),
		ExtraHosts:    stringList(mapGet(n, "extra_hosts")),
		Profiles:      stringList(mapGet(n, "profiles")),
		CapAdd:        stringList(mapGet(n, "cap_add")),
		CapDrop:       stringList(mapGet(n, "cap_drop")),
		DNS:           stringList(mapGet(n, "dns")),
		Healthcheck:   healthcheckOf(mapGet(n, "healthcheck")),
	}
	deploy := mapGet(n, "deploy")
	if deploy != nil {
		s.Scale = intValue(mapGet(deploy, "replicas"), 1)
		limits := mapGet(mapGet(deploy, "resources"), "limits")
		s.CPULimit = nodeString(mapGet(limits, "cpus"))
		s.MemoryLimit = nodeString(mapGet(limits, "memory"))
	}
	s.LoggingDriver = nodeString(mapGet(mapGet(n, "logging"), "driver"))
	return s
}

func parseResources(n *yaml.Node) []model.NamedResource {
	out := []model.NamedResource{}
	if n == nil || n.Kind != yaml.MappingNode {
		return out
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		keyNode, val := n.Content[i], n.Content[i+1]
		r := model.NamedResource{Name: keyNode.Value, Line: keyNode.Line}
		if val.Kind == yaml.MappingNode {
			r.Driver = nodeString(mapGet(val, "driver"))
			r.External = boolValue(mapGet(val, "external"))
			r.Internal = boolValue(mapGet(val, "internal"))
			r.Summary = mapSummary(val)
		} else if val.Tag != "!!null" {
			r.Summary = nodeString(val)
		}
		out = append(out, r)
	}
	return out
}

func mapSummary(m *yaml.Node) string {
	keys := []string{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		keys = append(keys, m.Content[i].Value)
	}
	return strings.Join(keys, ", ")
}

// FindService 按名称查找服务。
func FindService(p model.Project, name string) (model.Service, bool) {
	for _, s := range p.Services {
		if s.Name == name {
			return s, true
		}
	}
	return model.Service{}, false
}

// ProjectNames 返回项目名；未显式声明时从目录名推导。
func ProjectNames(p model.Project, dir string) string {
	if p.Name != "" {
		return p.Name
	}
	if dir != "" {
		parts := strings.Split(strings.ReplaceAll(dir, "\\", "/"), "/")
		for i := len(parts) - 1; i >= 0; i-- {
			if parts[i] != "" {
				return parts[i]
			}
		}
	}
	return "compose-app"
}
