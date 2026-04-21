# 1Panel MCP for Go

这是一个 Go 版 1Panel MCP 实现，参考 1Panel OpenAPI 定义实现以下能力：

- Website 管理
- Website 域名管理
- Website 反向代理管理
- SSL 证书管理
- DNS 账户管理

不实现数据库、应用、系统信息等其他示例能力。

## 配置

支持以下环境变量，优先级从左到右：

- `ONEPANEL_HOST` / `HOST` / `PANEL_HOST`
- `ONEPANEL_API_KEY` / `API_KEY` / `PANEL_ACCESS_TOKEN`

也可以通过启动参数传入：

```bash
go run . -transport stdio -host http://127.0.0.1:10010 -api-key your-api-key
```

也可以复制 `.env.example` 作为本地配置参考，但不要提交真实 `.env` 或 `test_instance_data`。

## 运行

```bash
go run . -transport stdio
```

HTTP 传输示例：

```bash
go run . -transport streamable-http -addr http://127.0.0.1:8000/mcp
```

## 已实现工具

- `create_managed_proxy_website`
- `list_websites`
- `get_website`
- `create_website`
- `update_website`
- `delete_website`
- `operate_website`
- `list_website_domains`
- `create_website_domain`
- `update_website_domain`
- `delete_website_domain`
- `list_website_proxies`
- `upsert_website_proxy`
- `delete_website_proxy`
- `set_website_proxy_status`
- `update_website_proxy_file`
- `list_ssl_certificates`
- `get_website_ssl`
- `list_acme_accounts`
- `create_ssl_certificate`
- `obtain_ssl_certificate`
- `update_ssl_certificate`
- `delete_ssl_certificates`
- `set_website_https`
- `list_dns_accounts`
- `create_dns_account`
- `update_dns_account`
- `delete_dns_account`

`create_managed_proxy_website` 是一个专用的一步式工具，只需要传入 `domain` 和 `proxy_address`。它会创建反向代理网站，监听 IPv6，自动选择可覆盖该域名的现有有效证书，启用 HTTPS、HTTP 到 HTTPS 跳转和 HSTS。HSTS 默认不包含子域名。创建后任一环节失败都会尝试强制删除刚创建的网站并返回错误。

## 测试

仓库根目录的 `test_instance_data` 会被 `integration_live_test.go` 自动读取。该文件用于本地真实 1Panel 实例测试，格式如下，并且已经被 `.gitignore` 排除：

```dotenv
HOST=http://127.0.0.1:10010
API_KEY=replace-with-your-1panel-api-key
```

运行：

```bash
go test ./...
```

这些测试会对示例 1Panel 实例执行真实的创建、查询、更新、删除操作。

## 发布前检查

- `bin/` 是本地构建产物目录，默认不提交。
- `.gitattributes` 已配置常见压缩包、发布二进制、图片和 PDF 使用 Git LFS。
- `.env`、`test_instance_data`、证书和私钥文件不要提交。
- 发布到 GitHub 前建议开启 secret scanning 和 Dependabot alerts。

## GitHub Actions

仓库包含两个工作流：

- `.github/workflows/ci.yml`：在 `main`、`master` 和 Pull Request 上运行 `gofmt` 检查、`go vet`、`go test -race ./...` 和 `go build -trimpath ./...`。
- `.github/workflows/codeql.yml`：在 `main`、`master`、Pull Request、每周定时任务上运行 Go CodeQL 安全分析。
- `.github/workflows/release.yml`：推送 `v*` tag 后自动构建 Linux、macOS、Windows 发行包，生成 `SHA256SUMS`，创建 GitHub Release，并使用 GitHub Artifact Attestations 生成构建 provenance。

发布示例：

```bash
git tag v0.1.0
git push origin v0.1.0
```

下载 Release 资产后可以验证 attestation：

```bash
gh attestation verify mcp-1panel-go-linux-amd64.tar.gz -R owner/repo
```

## 开发脚本

`scripts/extract_openapi_subset.py` 用于从上层 workspace 的 `api.json` 提取本项目关注的 OpenAPI 子集。它不是运行 MCP 服务的必需文件。
