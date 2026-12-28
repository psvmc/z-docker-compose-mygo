package model

import "time"

// KV 表示环境变量或标签键值对；HasValue 为 false 表示仅声明键名（如 - DEBUG）。
type KV struct {
	Key      string
	Value    string
	HasValue bool
}

// Healthcheck 是服务的健康检查配置视图。
type Healthcheck struct {
	Defined     bool
	Test        string
	Interval    string
	Timeout     string
	Retries     int
	StartPeriod string
	Disable     bool
}

// Service 是从 Compose 文档中提取的服务配置视图。
type Service struct {
	Name          string
	Line          int
	Image         string
	Build         string
	HasBuild      bool
	ContainerName string
	Hostname      string
	Restart       string
	Command       string
	Entrypoint    string
	WorkingDir    string
	User          string
	StopGrace     string
	NetworkMode   string
	Privileged    bool
	ReadOnly      bool
	Init          bool
	StdinOpen     bool
	TTY           bool
	Scale         int
	Ports         []string
	Expose        []string
	Environment   []KV
	Volumes       []string
	Networks      []string
	DependsOn     []string
	Labels        []KV
	ExtraHosts    []string
	Profiles      []string
	CapAdd        []string
	CapDrop       []string
	DNS           []string
	Healthcheck   Healthcheck
	CPULimit      string
	MemoryLimit   string
	LoggingDriver string
}

// NamedResource 表示顶层 networks / volumes / configs / secrets 定义。
type NamedResource struct {
	Name     string
	Line     int
	Driver   string
	External bool
	Internal bool
	Summary  string
}

// YAMLAnchor 是 YAML 源码中的锚点定义及其直接引用。
type YAMLAnchor struct {
	Name       string
	Path       string
	Line       int
	Column     int
	Definition string
	References []YAMLAnchorReference
}

type YAMLAnchorReference struct {
	Path    string
	Line    int
	Service string
}

// Project 是解析后的 Compose 项目结构。
type Project struct {
	Name     string
	Version  string
	Services []Service
	Networks []NamedResource
	Volumes  []NamedResource
	Configs  []NamedResource
	Secrets  []NamedResource
	Anchors  []YAMLAnchor
	ParseErr string
}

// Diagnostic 是一条静态检查诊断。
type Diagnostic struct {
	Severity string // error / warning / info
	Service  string
	Field    string
	Title    string
	Detail   string
}

// RecentProject 是本地数据库记录的最近项目。
type RecentProject struct {
	Path         string
	Name         string
	ServiceCount int
	Pinned       bool
	LastOpened   time.Time
}

// Snapshot 是一份配置版本快照。
type Snapshot struct {
	ID           int64
	ProjectKey   string
	Label        string
	Note         string
	YAML         string
	Env          string
	ServiceCount int
	CreatedAt    time.Time
}

// CustomTemplate 是用户保存到本地数据库的自定义模板。
type CustomTemplate struct {
	ID          int64
	Name        string
	Description string
	Category    string
	YAML        string
	CreatedAt   time.Time
}

// Template 描述内置或自定义的项目模板。
type Template struct {
	ID          string
	Name        string
	Category    string
	Description string
	Highlights  []string
	YAML        string
	CustomID    int64
}

// ServiceFormDraft 是服务基础配置的表单草稿。
type BasicDraft struct {
	NewName       string
	Image         string
	Build         string
	ContainerName string
	Hostname      string
	Restart       string
	Command       string
	Entrypoint    string
	WorkingDir    string
	User          string
	StopGrace     string
	NetworkMode   string
	Privileged    bool
	ReadOnly      bool
	Init          bool
	StdinOpen     bool
	TTY           bool
}

// ResourceDraft 是部署资源与日志配置的表单草稿。
type ResourceDraft struct {
	CPULimit      string
	MemoryLimit   string
	Scale         int
	LoggingDriver string
}
