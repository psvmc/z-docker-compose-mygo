package service

import (
	"reflect"
	"strings"
	"testing"

	"compose-studio/model"
)

const sampleYAML = `name: demo
x-team: infra # 团队标签
services:
  web:
    image: nginx:1.27-alpine # 网关镜像
    restart: always
    ports:
      - "8080:80"
    environment:
      APP_ENV: prod
      DEBUG:
    volumes:
      - webdata:/var/www/html
    networks: [app-net]
    depends_on:
      - db
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_PASSWORD: ${PG_PASS:-secret}
networks:
  app-net:
    driver: bridge
volumes:
  webdata:
`

func TestParseAndPreserveUnknownFields(t *testing.T) {
	p := ParseCompose(sampleYAML)
	if p.ParseErr != "" || len(p.Services) != 2 {
		t.Fatalf("解析失败: %s, 服务数 %d", p.ParseErr, len(p.Services))
	}
	web, ok := FindService(p, "web")
	if !ok || web.Image != "nginx:1.27-alpine" || len(web.Environment) != 2 || web.Environment[1].HasValue {
		t.Fatalf("web 解析异常: %+v", web)
	}
	out, err := AddService(sampleYAML, "cache", "redis:7-alpine")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "x-team: infra # 团队标签") || !strings.Contains(out, "nginx:1.27-alpine # 网关镜像") {
		t.Fatalf("未知字段或注释丢失:\n%s", out)
	}
	p2 := ParseCompose(out)
	if _, ok := FindService(p2, "cache"); !ok {
		t.Fatal("未找到新增服务")
	}
}

func TestComposeAnchorsInStaticDiagnostics(t *testing.T) {
	src := `x-service: &service
  image: &image nginx
  restart: always
x-common-env: &common-env
  APP_ENV: prod
  PRIORITY: common
  FROM_SHELL:
x-shared-env: &shared-env
  <<: *common-env
  REGION: shared
x-other-env: &other-env
  PRIORITY: other
  REGION: other
  EXTRA: enabled
x-logging: &logging
  driver: json-file
services:
  app:
    restart: "no"
    <<: *service
    logging: *logging
    environment:
      <<: [*shared-env, *other-env]
      APP_ENV: stage
  worker:
    image: *image
    environment: *shared-env
`
	project, diags := ValidateCompose(src)
	if project.ParseErr != "" || len(diags) != 1 || diags[0].Severity != "info" {
		t.Fatalf("配置应通过静态检查: %+v", diags)
	}
	app, ok := FindService(project, "app")
	if !ok || app.Image != "nginx" || app.Restart != "no" || app.LoggingDriver != "json-file" {
		t.Fatalf("服务合并或日志别名解析失败: %+v", app)
	}
	wantEnv := []model.KV{
		{Key: "APP_ENV", Value: "stage", HasValue: true},
		{Key: "REGION", Value: "shared", HasValue: true},
		{Key: "PRIORITY", Value: "common", HasValue: true},
		{Key: "FROM_SHELL"},
		{Key: "EXTRA", Value: "enabled", HasValue: true},
	}
	if !reflect.DeepEqual(app.Environment, wantEnv) {
		t.Fatalf("环境变量合并异常: %+v", app.Environment)
	}
	worker, ok := FindService(project, "worker")
	if !ok || worker.Image != "nginx" || len(worker.Environment) != 4 {
		t.Fatalf("镜像或环境变量别名解析失败: %+v", worker)
	}

	literalKey := ParseCompose(`services: {app: {image: nginx, environment: {"<<": literal}}}`)
	app, ok = FindService(literalKey, "app")
	wantLiteral := []model.KV{{Key: "<<", Value: "literal", HasValue: true}}
	if !ok || !reflect.DeepEqual(app.Environment, wantLiteral) {
		t.Fatalf("带引号的键 << 应按普通字符串读取: %+v", app.Environment)
	}
}

func TestComposeInvalidAnchorMerges(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want string
	}{
		{`services: {app: {<<: nginx}}`, "必须引用映射"},
		{`services: {app: &app {<<: *app}}`, "循环引用"},
	} {
		p := ParseCompose(tc.src)
		if !strings.Contains(p.ParseErr, tc.want) {
			t.Errorf("ParseCompose(%q) 错误为 %q，应包含 %q", tc.src, p.ParseErr, tc.want)
		}
	}
}

func TestUpdateYAMLAnchorPreservesReferences(t *testing.T) {
	src := `x-default: &default {APP_ENV: prod}
x-shared: &shared
  <<: *default
  FLAG: on
services:
  web:
    image: nginx
    environment: *shared
  worker:
    image: busybox
    environment:
      <<: *shared
      FLAG: off
`
	p := ParseCompose(src)
	shared := p.Anchors[1]
	if got, err := UpdateYAMLAnchor(src, shared, shared.Definition); err != nil || got != src {
		t.Fatalf("未修改的锚点不应重写文件: %v", err)
	}
	next, err := UpdateYAMLAnchor(src, shared, "<<: *default\nFLAG: stage\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(next, "x-shared: &shared") || strings.Count(next, "*shared") != 2 {
		t.Fatalf("锚点及别名应保留:\n%s", next)
	}
	p = ParseCompose(next)
	web, _ := FindService(p, "web")
	worker, _ := FindService(p, "worker")
	if p.ParseErr != "" || len(web.Environment) != 2 || web.Environment[0].Value != "stage" ||
		web.Environment[1].Value != "prod" || len(worker.Environment) != 2 || worker.Environment[0].Value != "off" {
		t.Fatalf("锚点编辑后服务继承异常: %+v", p)
	}

	for _, invalid := range []string{"FLAG: [", "<<: *missing", "<<: *shared", "null"} {
		if _, err := UpdateYAMLAnchor(src, shared, invalid); err == nil {
			t.Errorf("应拒绝无法解析或无法被合并的锚点内容 %q", invalid)
		}
	}
}

func TestServiceCRUDAndReferences(t *testing.T) {
	src, err := SetServiceList(sampleYAML, "web", "ports", []string{"8080:80", "8443:443/tcp", "  "})
	if err != nil {
		t.Fatal(err)
	}
	src, err = SetServiceKV(src, "web", "environment", []model.KV{{Key: "APP_ENV", Value: "stage", HasValue: true}, {Key: "FLAG"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SetServiceKV(src, "web", "environment", []model.KV{{Key: "A", HasValue: true}, {Key: "A", HasValue: true}}); err == nil {
		t.Fatal("重复环境变量键名应报错")
	}
	src, err = UpdateBasic(src, "web", model.BasicDraft{NewName: "frontend", Image: "nginx:1.28", Restart: "unless-stopped"})
	if err != nil {
		t.Fatal(err)
	}
	p := ParseCompose(src)
	front, _ := FindService(p, "frontend")
	if len(front.Ports) != 2 || front.Image != "nginx:1.28" {
		t.Fatalf("基础更新未生效: %+v", front)
	}
	// db 不依赖 web，给 db 加对 web 的依赖测试重命名同步
	src, _ = SetServiceList(src, "db", "depends_on", []string{"frontend"})
	src, err = RenameService(src, "frontend", "portal")
	if err != nil {
		t.Fatal(err)
	}
	db, _ := FindService(ParseCompose(src), "db")
	if len(db.DependsOn) != 1 || db.DependsOn[0] != "portal" {
		t.Fatalf("重命名未同步 depends_on: %+v", db.DependsOn)
	}
	src, err = RemoveService(src, "portal")
	if err != nil {
		t.Fatal(err)
	}
	db, _ = FindService(ParseCompose(src), "db")
	if len(db.DependsOn) != 0 {
		t.Fatalf("删除服务后未清理依赖: %+v", db.DependsOn)
	}
}

func TestResourceReferenceProtectionAndHealth(t *testing.T) {
	if _, err := RemoveTopLevelResource(sampleYAML, "volumes", "webdata"); err == nil {
		t.Fatal("被服务使用的卷不应允许直接删除")
	}
	out, err := SetTopLevelResource(sampleYAML, "networks", "metrics-net", "bridge", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "internal: true") {
		t.Fatalf("网络属性未写入:\n%s", out)
	}
	out, err = UpdateHealth(sampleYAML, "db", model.Healthcheck{Defined: true, Test: "pg_isready -U postgres", Interval: "10s", Retries: 3})
	if err != nil {
		t.Fatal(err)
	}
	db, _ := FindService(ParseCompose(out), "db")
	if !db.Healthcheck.Defined || db.Healthcheck.Interval != "10s" {
		t.Fatalf("健康检查写入失败: %+v", db.Healthcheck)
	}
}

func TestValidationTopologyAndEnv(t *testing.T) {
	bad := `services:
  a:
    image: nginx
    ports: ["8080:80", "8080:81"]
    depends_on: [b, ghost]
    networks: [missing-net]
  b:
    image: redis
    depends_on: [a]
`
	_, diags := ValidateCompose(bad)
	var hasCycle, hasMissing bool
	for _, d := range diags {
		if strings.Contains(d.Title, "循环") {
			hasCycle = true
		}
		if strings.Contains(d.Title, "不存在") {
			hasMissing = true
		}
	}
	if !hasCycle || !hasMissing {
		t.Fatalf("诊断未覆盖循环依赖或幽灵依赖: %+v", diags)
	}
	layers := BuildTopology(ParseCompose(sampleYAML))
	if len(layers) != 2 {
		t.Fatalf("拓扑层数预期 2，实际 %d", len(layers))
	}
	interp := Interpolate("url: ${HOST:-localhost}:${PORT} $${RAW} ${EMPTY-def}", map[string]string{"PORT": "8080", "EMPTY": ""})
	if interp != "url: localhost:8080 ${RAW} " {
		t.Fatalf("插值结果不符预期: %s", interp)
	}
}

func TestEnvRoundTrip(t *testing.T) {
	env := "POSTGRES_PASSWORD=secret\nDEBUG=true # 注释\nQUOTED=\"hello world\"\n"
	items := ParseEnv(env)
	if len(items) != 3 || items[2].Value != "hello world" || items[1].Value != "true" {
		t.Fatalf(".env 解析异常: %+v", items)
	}
	again := ParseEnv(FormatEnv(items))
	if len(again) != 3 || again[2].Value != "hello world" {
		t.Fatalf(".env 序列化回读异常: %+v", again)
	}
}

func TestVariablePortValidation(t *testing.T) {
	cases := []string{
		`"${GATEWAY_PORT:-8088}:8080"`,
		`"${BIND_IP:-127.0.0.1}:${GATEWAY_PORT:-8088}:8080/tcp"`,
		`"${HTTP_PORT}:80"`,
		`"${HTTP_PORT}:${CONTAINER_PORT}"`,
		`"[::1]:8080:80"`,
		`"9000-9010:9000-9010/udp"`,
	}
	for _, p := range cases {
		yamlText := "services:\n  web:\n    image: nginx\n    ports:\n      - " + p + "\n"
		_, diags := ValidateComposeWithEnv(yamlText, nil)
		for _, d := range diags {
			if d.Severity == "error" && d.Field == "ports" {
				t.Errorf("合法变量端口 %s 不应报错，却报: %s - %s", p, d.Title, d.Detail)
			}
		}
	}

	// 无默认值变量在 .env 中配置为非法端口时应被识别
	yamlWithVar := `services:
  web:
    image: nginx
    ports:
      - "${HTTP_PORT}:80"
`
	_, diags := ValidateComposeWithEnv(yamlWithVar, ParseEnv("HTTP_PORT=99999\n"))
	foundErr := false
	for _, d := range diags {
		if d.Field == "ports" && d.Severity == "error" {
			foundErr = true
		}
	}
	if !foundErr {
		t.Error(".env 将 HTTP_PORT 设为 99999 时应报端口超出有效范围")
	}

	// 解析后的宿主机端口重复仍应检测
	yamlDup := `services:
  a:
    image: nginx
    ports: ["${PORT:-8080}:80"]
  b:
    image: nginx
    ports: ["8080:81"]
`
	_, diags = ValidateCompose(yamlDup)
	foundDup := false
	for _, d := range diags {
		if d.Title == "宿主机端口可能被重复占用" {
			foundDup = true
		}
	}
	if !foundDup {
		t.Error("变量解析后宿主机端口 8080 重复应给出警告")
	}
}
