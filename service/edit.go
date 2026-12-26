package service

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"compose-studio/model"
	"compose-studio/util"
)

var namePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,62}$`)

// ValidateName 校验 Compose 服务名或资源名。
func ValidateName(name string) error {
	name = strings.TrimSpace(name)
	if !namePattern.MatchString(name) {
		return util.NewError("INVALID_NAME", "名称需以字母或数字开头，仅包含字母、数字、点、下划线或连字符（最长 63 字符）", nil)
	}
	return nil
}

func mutateCompose(src string, fn func(root *yaml.Node) error) (string, error) {
	doc, err := parseDocument(src)
	if err != nil {
		return "", err
	}
	root := docRoot(doc)
	if err := fn(root); err != nil {
		return "", err
	}
	return marshalRoot(doc)
}

func getServicesMap(root *yaml.Node) (*yaml.Node, error) {
	svcs := mapEnsure(root, "services")
	if svcs.Kind != yaml.MappingNode {
		return nil, util.NewError("SERVICES_TYPE", "services 节点格式异常，无法写入服务", nil)
	}
	return svcs, nil
}

func getServiceNode(root *yaml.Node, name string) (*yaml.Node, error) {
	svcs := mapGet(root, "services")
	n := mapGet(svcs, name)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil, util.NewError("SERVICE_MISSING", fmt.Sprintf("未找到服务“%s”，它可能已被删除", name), nil)
	}
	return n, nil
}

// AddService 新增一个服务节点。
func AddService(src, name, image string) (string, error) {
	name = strings.TrimSpace(name)
	image = strings.TrimSpace(image)
	if err := ValidateName(name); err != nil {
		return "", err
	}
	if image == "" {
		return "", util.NewError("IMAGE_EMPTY", "请填写服务镜像地址，例如 nginx:1.27-alpine", nil)
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		svcs, err := getServicesMap(root)
		if err != nil {
			return err
		}
		if mapGet(svcs, name) != nil {
			return util.NewError("SERVICE_DUPLICATE", "服务名称“"+name+"”已存在，请换一个名称", nil)
		}
		svc := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		mapSet(svc, "image", strNode(image))
		mapSet(svc, "restart", strNode("unless-stopped"))
		mapSet(svcs, name, svc)
		return nil
	})
}

// RemoveService 删除服务，并清理其他服务指向它的 depends_on 依赖。
func RemoveService(src, name string) (string, error) {
	return mutateCompose(src, func(root *yaml.Node) error {
		svcs, err := getServicesMap(root)
		if err != nil {
			return err
		}
		if mapGet(svcs, name) == nil {
			return util.NewError("SERVICE_MISSING", "要删除的服务不存在", nil)
		}
		mapDelete(svcs, name)
		for i := 0; i+1 < len(svcs.Content); i += 2 {
			node := svcs.Content[i+1]
			removeNameFromList(mapGet(node, "depends_on"), name)
			removeNameFromList(mapGet(node, "links"), name)
		}
		return nil
	})
}

func removeNameFromList(n *yaml.Node, target string) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.SequenceNode:
		kept := make([]*yaml.Node, 0, len(n.Content))
		for _, c := range n.Content {
			if c.Value != target {
				kept = append(kept, c)
			}
		}
		n.Content = kept
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == target {
				mapDelete(n, target)
				return
			}
		}
	}
}

// DuplicateService 复制一个服务并生成唯一的新名称。
func DuplicateService(src, name, newName string) (string, error) {
	newName = strings.TrimSpace(newName)
	if err := ValidateName(newName); err != nil {
		return "", err
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		svcs, err := getServicesMap(root)
		if err != nil {
			return err
		}
		orig := mapGet(svcs, name)
		if orig == nil {
			return util.NewError("SERVICE_MISSING", "找不到要复制的服务", nil)
		}
		if mapGet(svcs, newName) != nil {
			return util.NewError("SERVICE_DUPLICATE", "服务名称“"+newName+"”已存在", nil)
		}
		cp := cloneNode(orig)
		if cn := mapGet(cp, "container_name"); cn != nil && cn.Value != "" {
			mapSet(cp, "container_name", strNode(cn.Value+"-"+newName))
		}
		mapSet(svcs, newName, cp)
		return nil
	})
}

func renameServiceNode(root *yaml.Node, oldName, newName string) error {
	newName = strings.TrimSpace(newName)
	if oldName == newName {
		return nil
	}
	if err := ValidateName(newName); err != nil {
		return err
	}
	svcs, err := getServicesMap(root)
	if err != nil {
		return err
	}
	if mapGet(svcs, newName) != nil {
		return util.NewError("SERVICE_DUPLICATE", "服务名称“"+newName+"”已被占用", nil)
	}
	idx := -1
	for i := 0; i+1 < len(svcs.Content); i += 2 {
		if svcs.Content[i].Value == oldName {
			idx = i
			break
		}
	}
	if idx < 0 {
		return util.NewError("SERVICE_MISSING", "找不到要重命名的服务", nil)
	}
	svcs.Content[idx].Value = newName
	svcs.Content[idx].Style = 0
	for i := 0; i+1 < len(svcs.Content); i += 2 {
		node := svcs.Content[i+1]
		dep := mapGet(node, "depends_on")
		if dep != nil && dep.Kind == yaml.SequenceNode {
			for _, c := range dep.Content {
				if c.Value == oldName {
					c.Value = newName
				}
			}
		} else if dep != nil && dep.Kind == yaml.MappingNode {
			for k := 0; k+1 < len(dep.Content); k += 2 {
				if dep.Content[k].Value == oldName {
					dep.Content[k].Value = newName
				}
			}
		}
		nm := mapGet(node, "network_mode")
		if nm != nil && nm.Value == "service:"+oldName {
			nm.Value = "service:" + newName
		}
	}
	return nil
}

// RenameService 重命名服务，并同步更新所有依赖引用。
func RenameService(src, oldName, newName string) (string, error) {
	return mutateCompose(src, func(root *yaml.Node) error {
		return renameServiceNode(root, oldName, newName)
	})
}

// UpdateBasic 更新服务基础字段；空字符串或 false 会清理对应可选键以保持文件整洁。
func UpdateBasic(src, name string, d model.BasicDraft) (string, error) {
	return mutateCompose(src, func(root *yaml.Node) error {
		if strings.TrimSpace(d.NewName) != "" && d.NewName != name {
			if err := renameServiceNode(root, name, d.NewName); err != nil {
				return err
			}
			name = strings.TrimSpace(d.NewName)
		}
		svc, err := getServiceNode(root, name)
		if err != nil {
			return err
		}
		if strings.TrimSpace(d.Image) == "" && strings.TrimSpace(d.Build) == "" {
			return util.NewError("IMAGE_OR_BUILD", "镜像地址与构建目录至少需要填写一项", nil)
		}
		setOrDeleteStr(svc, "image", d.Image)
		if strings.TrimSpace(d.Build) == "" {
			mapDelete(svc, "build")
		} else {
			setOrDeleteStr(svc, "build", d.Build)
		}
		setOrDeleteStr(svc, "container_name", d.ContainerName)
		setOrDeleteStr(svc, "hostname", d.Hostname)
		if strings.TrimSpace(d.Restart) == "" || strings.TrimSpace(d.Restart) == "no" {
			if strings.TrimSpace(d.Restart) == "no" {
				mapSet(svc, "restart", strNode("no"))
			} else {
				mapDelete(svc, "restart")
			}
		} else {
			setOrDeleteStr(svc, "restart", d.Restart)
		}
		setOrDeleteStr(svc, "command", d.Command)
		setOrDeleteStr(svc, "entrypoint", d.Entrypoint)
		setOrDeleteStr(svc, "working_dir", d.WorkingDir)
		setOrDeleteStr(svc, "user", d.User)
		setOrDeleteStr(svc, "stop_grace_period", d.StopGrace)
		setOrDeleteStr(svc, "network_mode", d.NetworkMode)
		setOrDeleteBool(svc, "privileged", d.Privileged)
		setOrDeleteBool(svc, "read_only", d.ReadOnly)
		setOrDeleteBool(svc, "init", d.Init)
		setOrDeleteBool(svc, "stdin_open", d.StdinOpen)
		setOrDeleteBool(svc, "tty", d.TTY)
		return nil
	})
}

var listFields = map[string]bool{
	"ports": true, "expose": true, "volumes": true, "networks": true,
	"extra_hosts": true, "profiles": true, "cap_add": true, "cap_drop": true,
	"dns": true, "depends_on": true,
}

// SetServiceList 更新服务的字符串列表字段（端口、环境挂载、网络、依赖等）。
func SetServiceList(src, name, field string, items []string) (string, error) {
	if !listFields[field] {
		return "", util.NewError("FIELD_DENIED", "不支持的列表字段："+field, nil)
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		svc, err := getServiceNode(root, name)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		uniq := make([]string, 0, len(items))
		for _, s := range items {
			s = strings.TrimSpace(s)
			if s != "" && !seen[s] {
				seen[s] = true
				uniq = append(uniq, s)
			}
		}
		if len(uniq) == 0 {
			mapDelete(svc, field)
		} else {
			mapSet(svc, field, seqStrings(uniq))
		}
		return nil
	})
}

var kvFields = map[string]bool{"environment": true, "labels": true}

// SetServiceKV 更新环境变量或标签映射。
func SetServiceKV(src, name, field string, items []model.KV) (string, error) {
	if !kvFields[field] {
		return "", util.NewError("FIELD_DENIED", "不支持的键值字段："+field, nil)
	}
	return mutateCompose(src, func(root *yaml.Node) error {
		svc, err := getServiceNode(root, name)
		if err != nil {
			return err
		}
		seen := map[string]int{}
		for i, kv := range items {
			k := strings.TrimSpace(kv.Key)
			if k == "" {
				continue
			}
			if j, ok := seen[k]; ok {
				return util.NewError("KV_DUPLICATE", fmt.Sprintf("键名“%s”重复出现（第 %d 项），请先去重", k, j+1), nil)
			}
			seen[k] = i
		}
		node := kvMapNode(items)
		if len(node.Content) == 0 {
			mapDelete(svc, field)
		} else {
			mapSet(svc, field, node)
		}
		return nil
	})
}

// UpdateHealth 更新服务健康检查配置。
func UpdateHealth(src, name string, hc model.Healthcheck) (string, error) {
	return mutateCompose(src, func(root *yaml.Node) error {
		svc, err := getServiceNode(root, name)
		if err != nil {
			return err
		}
		if !hc.Defined {
			mapDelete(svc, "healthcheck")
			return nil
		}
		old := mapGet(svc, "healthcheck")
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if old != nil && old.Kind == yaml.MappingNode {
			node = cloneNode(old)
		}
		if strings.TrimSpace(hc.Test) != "" {
			setOrDeleteStr(node, "test", hc.Test)
		} else if !hc.Disable {
			return util.NewError("HC_TEST_EMPTY", "启用健康检查时必须填写检测命令（test）", nil)
		}
		setOrDeleteStr(node, "interval", hc.Interval)
		setOrDeleteStr(node, "timeout", hc.Timeout)
		if hc.Retries > 0 {
			mapSet(node, "retries", intNode(hc.Retries))
		} else {
			mapDelete(node, "retries")
		}
		setOrDeleteStr(node, "start_period", hc.StartPeriod)
		setOrDeleteBool(node, "disable", hc.Disable)
		mapSet(svc, "healthcheck", node)
		return nil
	})
}

// UpdateResources 更新副本数、CPU/内存限制与日志驱动。
func UpdateResources(src, name string, d model.ResourceDraft) (string, error) {
	return mutateCompose(src, func(root *yaml.Node) error {
		svc, err := getServiceNode(root, name)
		if err != nil {
			return err
		}
		cpu := strings.TrimSpace(d.CPULimit)
		mem := strings.TrimSpace(d.MemoryLimit)
		if d.Scale > 1 || cpu != "" || mem != "" {
			deploy := mapEnsure(svc, "deploy")
			if d.Scale > 0 {
				mapSet(deploy, "replicas", intNode(d.Scale))
			} else {
				mapDelete(deploy, "replicas")
			}
			if cpu != "" || mem != "" {
				limits := mapEnsure(mapEnsure(deploy, "resources"), "limits")
				setOrDeleteStr(limits, "cpus", cpu)
				setOrDeleteStr(limits, "memory", mem)
			} else if res := mapGet(deploy, "resources"); res != nil {
				mapDelete(res, "limits")
				if len(res.Content) == 0 {
					mapDelete(deploy, "resources")
				}
			}
		} else if deploy := mapGet(svc, "deploy"); deploy != nil {
			mapDelete(deploy, "replicas")
			if res := mapGet(deploy, "resources"); res != nil {
				mapDelete(res, "limits")
			}
			if len(deploy.Content) == 0 {
				mapDelete(svc, "deploy")
			}
		}
		if strings.TrimSpace(d.LoggingDriver) == "" {
			mapDelete(svc, "logging")
		} else {
			ld := mapEnsure(svc, "logging")
			setOrDeleteStr(ld, "driver", d.LoggingDriver)
		}
		return nil
	})
}

// SuggestServiceName 为复制或新增生成不冲突的名称。
func SuggestServiceName(p model.Project, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "service"
	}
	candidate := base
	for i := 2; ; i++ {
		if _, ok := FindService(p, candidate); !ok {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
}
