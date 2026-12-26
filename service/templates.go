package service

import "compose-studio/model"

// BuiltInTemplates 返回精选商业场景模板库。
func BuiltInTemplates() []model.Template {
	return []model.Template{
		{
			ID: "fullstack-go", Name: "Web 全栈应用（API + PostgreSQL + Redis）", Category: "全栈开发",
			Description: "适合 Go / Node / Java 后端与前端分离项目，内置数据库健康检查、缓存、反向代理与持久化数据卷。",
			Highlights:  []string{"Nginx 接入 80 端口", "PostgreSQL 16 健康检查", "Redis 7 持久化", "API 与数据库依赖编排"},
			YAML: `name: fullstack-app

services:
  gateway:
    image: nginx:1.27-alpine
    restart: unless-stopped
    ports:
      - "80:80"
    volumes:
      - ./nginx.conf:/etc/nginx/conf.d/default.conf:ro
    depends_on:
      api:
        condition: service_healthy
    networks: [app-net]

  api:
    image: ${API_IMAGE:-ghcr.io/example/api:latest}
    build: .
    restart: unless-stopped
    environment:
      APP_ENV: production
      DB_DSN: postgres://app:${POSTGRES_PASSWORD:-change_me}@postgres:5432/appdb?sslmode=disable
      REDIS_ADDR: redis:6379
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_started
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/healthz"]
      interval: 15s
      timeout: 5s
      retries: 5
    networks: [app-net]

  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_DB: appdb
      POSTGRES_USER: app
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-change_me}
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app -d appdb"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks: [app-net]

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    command: redis-server --appendonly yes
    volumes:
      - redisdata:/data
    networks: [app-net]

networks:
  app-net:
    driver: bridge

volumes:
  pgdata:
  redisdata:
`,
		},
		{
			ID: "wordpress", Name: "WordPress 企业建站", Category: "内容站点",
			Description: "WordPress 最新版搭配 MariaDB 11 与自动持久化目录，开箱即用的企业门户与博客方案。",
			Highlights:  []string{"WordPress 6 + PHP 8.3", "MariaDB 11 LTS", "独立外网端口 8088", "数据卷自动备份友好"},
			YAML: `name: wordpress-site

services:
  wordpress:
    image: wordpress:6-php8.3-apache
    restart: unless-stopped
    ports:
      - "8088:80"
    environment:
      WORDPRESS_DB_HOST: db:3306
      WORDPRESS_DB_USER: wp_user
      WORDPRESS_DB_PASSWORD: ${WP_DB_PASSWORD:-strong_password}
      WORDPRESS_DB_NAME: wordpress
    volumes:
      - wp_html:/var/www/html
    depends_on:
      db:
        condition: service_healthy
    networks: [wp-net]

  db:
    image: mariadb:11.4
    restart: unless-stopped
    environment:
      MYSQL_DATABASE: wordpress
      MYSQL_USER: wp_user
      MYSQL_PASSWORD: ${WP_DB_PASSWORD:-strong_password}
      MYSQL_ROOT_PASSWORD: ${WP_ROOT_PASSWORD:-root_password}
    volumes:
      - db_data:/var/lib/mysql
    healthcheck:
      test: ["CMD", "healthcheck.sh", "--connect", "--innodb_initialized"]
      interval: 10s
      timeout: 5s
      retries: 10
    networks: [wp-net]

networks:
  wp-net:
    driver: bridge

volumes:
  wp_html:
  db_data:
`,
		},
		{
			ID: "data-stack", Name: "后端数据底座（PostgreSQL + Redis + MinIO）", Category: "数据存储",
			Description: "面向微服务后端的基础中间件套件，包含关系型数据库、缓存队列与 S3 兼容对象存储。",
			Highlights:  []string{"PostgreSQL 16", "Redis 7 密码认证", "MinIO 对象存储控制台", "独立数据卷"},
			YAML: `name: data-platform

services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: dev
      POSTGRES_PASSWORD: ${PG_PASSWORD:-dev_only_123}
      POSTGRES_DB: appdb
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U dev -d appdb"]
      interval: 5s
      timeout: 3s
      retries: 10

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD:-dev_only_123}
    ports:
      - "6379:6379"
    volumes:
      - redisdata:/data

  minio:
    image: quay.io/minio/minio:latest
    restart: unless-stopped
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: ${MINIO_USER:-minioadmin}
      MINIO_ROOT_PASSWORD: ${MINIO_PASSWORD:-minioadmin123}
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - miniodata:/data

volumes:
  pgdata:
  redisdata:
  miniodata:
`,
		},
		{
			ID: "reverse-proxy", Name: "Nginx 反向代理 + TLS 证书管理", Category: "网关运维",
			Description: "统一入口反向代理，预置 HTTP/HTTPS 端口、静态配置挂载与证书目录挂载，适合多站点网关。",
			Highlights:  []string{"80 / 443 标准入口", "配置目录只读挂载", "日志目录持久化", "部署重启策略"},
			YAML: `name: edge-gateway

services:
  nginx:
    image: nginx:1.27-alpine
    restart: always
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./conf.d:/etc/nginx/conf.d:ro
      - ./certs:/etc/nginx/certs:ro
      - nginx_logs:/var/log/nginx
    healthcheck:
      test: ["CMD", "nginx", "-t"]
      interval: 30s
      timeout: 5s
      retries: 3
    logging:
      driver: json-file

volumes:
  nginx_logs:
`,
		},
		{
			ID: "observability", Name: "监控告警栈（Prometheus + Grafana + Node Exporter）", Category: "可观测性",
			Description: "一键搭建主机指标采集、PromQL 时序存储与 Grafana 可视化大盘，适合服务器日常运维。",
			Highlights:  []string{"Prometheus 2.53 长期存储", "Grafana 默认 3000 端口", "Node Exporter 主机指标", "预置数据源挂载目录"},
			YAML: `name: observability

services:
  prometheus:
    image: prom/prometheus:v2.53.1
    restart: unless-stopped
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - prom_data:/prometheus
    command:
      - --config.file=/etc/prometheus/prometheus.yml
      - --storage.tsdb.retention.time=15d
    networks: [monitor]

  grafana:
    image: grafana/grafana:11.1.0
    restart: unless-stopped
    ports:
      - "3000:3000"
    environment:
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_ADMIN_PASSWORD:-admin123}
    volumes:
      - grafana_data:/var/lib/grafana
      - ./grafana/provisioning:/etc/grafana/provisioning:ro
    depends_on: [prometheus]
    networks: [monitor]

  node-exporter:
    image: prom/node-exporter:v1.8.2
    restart: unless-stopped
    ports:
      - "9100:9100"
    networks: [monitor]

networks:
  monitor:
    driver: bridge

volumes:
  prom_data:
  grafana_data:
`,
		},
		{
			ID: "search-stack", Name: "日志与搜索（Elasticsearch + Kibana）", Category: "可观测性",
			Description: "单节点 Elasticsearch 8 全文搜索引擎配合 Kibana 控制台，适用于应用日志检索与业务搜索原型。",
			Highlights:  []string{"ES 单节点开发模式", "JVM 堆内存上限配置", "Kibana 中文界面可配置", "健康检查联动启动"},
			YAML: `name: search-suite

services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.14.3
    restart: unless-stopped
    environment:
      discovery.type: single-node
      xpack.security.enabled: "false"
      ES_JAVA_OPTS: -Xms512m -Xmx512m
    ports:
      - "9200:9200"
    volumes:
      - esdata:/usr/share/elasticsearch/data
    healthcheck:
      test: ["CMD-SHELL", "curl -fs http://localhost:9200/_cluster/health || exit 1"]
      interval: 15s
      timeout: 10s
      retries: 10
    networks: [es-net]

  kibana:
    image: docker.elastic.co/kibana/kibana:8.14.3
    restart: unless-stopped
    environment:
      ELASTICSEARCH_HOSTS: http://elasticsearch:9200
      I18N_LOCALE: zh-CN
    ports:
      - "5601:5601"
    depends_on:
      elasticsearch:
        condition: service_healthy
    networks: [es-net]

networks:
  es-net:
    driver: bridge

volumes:
  esdata:
`,
		},
	}
}
