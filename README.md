# DevOps Kit

将批量 IPv4 地址合并为**最小 CIDR 网段集合**，用于防火墙、WAF、封禁策略。不扩大封禁范围。支持 CIDR 反向展开、IP 包含判断、集合运算、列表规范化、ASN 反查等高级功能。

**技术栈**：Go + [Fiber](https://docs.gofiber.io) + [Swagger](https://github.com/swaggo/swag)（Swaggo）

## 特性亮点

- 🎯 **零扩张聚合**：最小 CIDR 集合，不扩大封禁范围
- 🚀 **高性能**：预分配内存、并发安全、4MB 请求限制
- 📊 **ASN 智能**：反查、聚类、分组、前缀查询、按属性过滤
- 🔧 **灵活输入**：支持数组、多行文本、逗号/空格分隔
- 📤 **多格式导出**：JSON/text/csv + iptables/nginx/cloudflare/阿里云/腾讯云
- 🛡️ **生产就绪**：完整错误处理、CORS、恢复中间件、健康检查

## 文档导航

- 📖 [用户指南](README.md) - 本文档（快速开始、架构、详细部署、API 文档）
- 🚀 [前端演示](web/index.html) - 本地交互式工具箱界面
- 📊 [OpenAPI 规范](api/openapi.yaml) - 标准 API 定义文件


## 功能概览

| 接口 | 说明 |
|------|------|
| `POST /v1/cidr/aggregate` | IP → 最小 CIDR 聚合 |
| `POST /v1/cidr/expand` | CIDR → IP 列表展开 |
| `POST /v1/cidr/contains` | 判断 IP 是否在 CIDR 内 |
| `POST /v1/cidr/merge` | CIDR 列表合并为最小 CIDR |
| `POST /v1/cidr/set` | 差集/交集/并集运算 |
| `POST /v1/cidr/normalize` | IP/CIDR 列表去重排序规范化 |
| `POST /v1/asn/lookup` | ASN 反查（IP → AS 号 / 机构 / 国家） |
| `POST /v1/asn/stats` | ASN 聚类统计（IP → top ASN 分布） |
| `POST /v1/asn/aggregate` | 按 ASN 分组聚合 CIDR |
| `POST /v1/asn/prefixes` | ASN → CIDR 正向查询（获取 ASN 宣告的前缀） |
| `POST /v1/asn/filter` | 按 ASN/国家/机构过滤 IP 列表 |
| `POST /v1/tools/ip-info` | IP 归属查询（代理 ip-api） |
| `POST /v1/tools/dns` | 域名解析（A/AAAA、CNAME、MX、TXT） |
| `GET /health` | 健康检查 |

**导出格式**：aggregate、expand、merge、asn/lookup 支持 `?format=text` 或 `?format=csv` 导出纯文本/CSV。

### 前端页面（HTML + JS + CSS）

项目提供纯静态前端，**九大模块**，每页内 Tab 切换子功能：

- **入口**：启动服务后访问 `http://localhost:8080/` 或打开 `web/index.html`
- **CIDR 聚合与展开**（`/cidr-aggregate-expand.html`）：IP → CIDR 聚合、CIDR → IP 展开（互为逆操作）
- **CIDR 运算**（`/cidr-ops.html`）：CIDR 合并、集合运算（差集/交集/并集）、IP 包含判断、列表规范化
- **ASN 工具**（`/asn-tools.html`）：ASN 反查、聚类统计、按 ASN 分组 CIDR、按属性过滤、ASN 前缀查询
- **编解码**（`/encode-tools.html`）：Base64、URL、JSON 格式化、YAML↔JSON（纯前端）
- **时间工具**（`/time-tools.html`）：时间戳转换、Cron 解析、时区转换（纯前端）
- **速查表**（`/lookup-tools.html`）：HTTP 状态码、进制转换、证书解析、UA 解析（纯前端）
- **正则与文本**（`/text-tools.html`）：正则测试、多行过滤、Diff 对比（纯前端）
- **安全与哈希**（`/crypto-tools.html`）：哈希（SHA-256/SHA-1）、JWT 解析、随机串生成（纯前端）
- **网络工具**（`/network-tools.html`）：子网计算、端口速查、IP 归属、域名解析（后两项经后端代理）

前端文件位于 `web/` 目录，使用公共样式 `css/common.css` 与 API 封装 `js/api.js`，无需构建，直接由服务根路径提供静态资源。支持：**不规则文本输入**（空格、逗号、换行等混合符号均可粘贴，各 Tab 提供「从文本提取 IP」或「从文本提取 CIDR/IP」按钮并回显）；结果区「复制结果」、请求中加载态、`localStorage.api_base` 配置 API 地址、键盘焦点可见性等。

---

## 快速开始

### 方式一：快速启动脚本（推荐）

**Windows：**
```bash
start.bat
```

**Linux/Mac：**
```bash
chmod +x start.sh
./start.sh
```

### 方式二：Docker（生产推荐）

```bash
docker-compose up -d
```

详见 [README.md](README.md) 完整部署指南。

---

### 配置

编辑 `configs/config.yaml`：

```yaml
server:
  port: 8080
  read_timeout_seconds: 3
  write_timeout_seconds: 3

cidr:
  max_ips_per_request: 10000   # 聚合接口单次最大 IP 数
  max_expand_ips: 65536         # 反向展开单次最大输出 IP 数

asn:
  enabled: true                # 是否启用 ASN 反查
  max_ips_per_request: 50      # 单次最大查询 IP 数
  api_url: "http://ip-api.com/batch"
  timeout_seconds: 10
  # 返回字段（可选：isp, city, countryCode, region, lat, lon, timezone, asname, mobile, proxy, hosting）
  fields:
    - query
    - status
    - message
    - country
    - countryCode
    - city
    - as
    - asname
    - org
    - isp
    - mobile
    - proxy
    - hosting
```

可通过环境变量 `CONFIG_PATH` 指定配置文件路径。

### 运行

```bash
go run ./cmd/server
```

默认监听 `:8080`。

go build -o devops-kit.exe ./cmd/server
./devops-kit.exe
```

---

## 生产部署指南

### Docker 容器化

```bash
# 1. 构建镜像
docker build -t devops-kit:latest .

# 2. 运行容器
docker run -d \
  --name devops-kit \
  -p 8080:8080 \
  -v $(pwd)/configs:/root/configs:ro \
  devops-kit:latest
```

### Kubernetes (K8s)

项目提供了完整的 K8s 部署示例，包括 `ConfigMap`、`Deployment`、`Service` 和 `Ingress`。

- **ConfigMap**: 用于管理配置文件
- **Deployment**: 3 副本高可用配置，包含存活（Liveness）与就绪（Readiness）探针
- **Service**: 内部负载均衡
- **Ingress**: 外部流量入口及限流策略

### Nginx 反向代理配置

建议在生产环境使用 Nginx 作为反向代理并启用速率限制：

```nginx
server {
    listen 80;
    server_name api.example.com;

    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req zone=api burst=20 nodelay;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

---

## 质量保证与优化

### 核心优化汇总
- **内存回收**：切片容量预分配，map 零内存结构体（O(1) 去重）。
- **性能优化**：uint32 处理 IP 排序，贪婪算法实现最小 CIDR 聚合。
- **安全保障**：4MB 请求体限制、CORS 支持、Panic 恢复机制、外部 API 超时保护。

### 检查清单
- [x] **单元测试**：27 个核心用例，覆盖算法、服务与工具类（通过率 100%）。
- [x] **代码质量**：0 警告（go vet），100% 公开接口注释覆盖。
- [x] **生产就绪**：健康检查端点、Docker/K8s 集成、结构化错误响应。

---

## 常见问题 (FAQ)

**Q: 为什么 ASN 查询失败？**
A: 请确认 `configs/config.yaml` 中的 `asn.enabled` 已设置为 `true`，并检查服务器对 `ip-api.com` 的网络连通性。

**Q: 聚合接口有 IP 数量限制吗？**
A: 默认限制为单次请求 10,000 个 IP，可在配置文件中调整 `max_ips_per_request`。

---

## 项目里程碑与规划

- [x] **Phase 1-2**: 核心 CIDR 聚合算法与多平台格式支持。
- [x] **Phase 3-5**: ASN 反查增强、聚类统计与前缀查询。
- [x] **Phase 6**: 全面代码审计与性能优化。
- [ ] **Next (v2.0)**: Redis 缓存集成、本地 GeoLite2 数据库、IPv6 完整支持。

---

## API

### Swagger UI

启动服务后访问：

- **http://localhost:8080/swagger/index.html**

### 健康检查

```
GET /health
→ 200 "OK"
```

### IP → CIDR 聚合

```
POST /v1/cidr/aggregate
Content-Type: application/json
```

**请求体：** `ips` 与 `raw` 至少其一；可同时提供，合并后去重。

**请求体示例（ips）：**

```json
{
  "ips": ["1.2.3.4", "1.2.3.5", "1.2.3.6", "1.2.3.7"],
  "mode": "strict",
  "options": {
    "max_expand_bits": 1,
    "max_rules": 100,
    "output_formats": ["iptables", "nginx", "cloudflare"]
  }
}
```

**请求体示例（raw 多行/逗号/空格分隔）：**

```json
{
  "raw": "1.2.3.4\n1.2.3.5 1.2.3.6, 1.2.3.7",
  "mode": "strict"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 raw 至少其一 | IPv4 地址列表 |
| `raw` | `string` | 与 ips 至少其一 | 多行/逗号/空格分隔的 IP 文本，自动解析、去重 |
| `mode` | `string` | ❌ | `strict`（默认，零扩大）/ `relaxed`（允许略扩大以满足 max_rules） |
| `options` | `object` | ❌ | 见下表 |

**options：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `max_expand_bits` | `number` | relaxed 模式允许扩展位数（1~3，当前未使用） |
| `max_rules` | `number` | 规则数上限；relaxed 模式下若 CIDR 数 > max_rules，自动合并相邻段（允许扩大小段空白）直至 ≤ max_rules；strict 模式仅用于 rule_limit_exceeded 提示 |
| `output_formats` | `[]string` | 需要返回的平台格式：`cidr`、`iptables`、`nginx`、`cloudflare`、`aliyun`（阿里云）、`tencent`（腾讯云）；指定后响应中返回 `formats` |

**成功响应：**

| 字段 | 说明 |
|------|------|
| `mode` | 实际使用的模式 |
| `input_count` | 输入 IP 条数（ips + raw 解析后合并前的数量） |
| `valid_ip_count` | 合法 IPv4 数（去重后） |
| `cidr_count` | 输出 CIDR 数 |
| `cidrs` | CIDR 列表 |
| `stats.merge_ratio` | 合并率：1 - cidr_count/valid_ip_count |
| `stats.rule_limit_exceeded` | 是否超过 options.max_rules |
| `formats` | 仅当 options.output_formats 指定时返回 |

**成功响应示例：**

```json
{
  "mode": "strict",
  "input_count": 4,
  "valid_ip_count": 4,
  "cidr_count": 1,
  "cidrs": ["1.2.3.4/30"],
  "stats": {
    "merge_ratio": 0.75,
    "rule_limit_exceeded": false
  },
  "formats": {
    "iptables": "-A INPUT -s 1.2.3.4/30 -j DROP",
    "nginx": "deny 1.2.3.4/30;",
    "cloudflare": "ip.src in {1.2.3.4/30}",
    "aliyun": "1.2.3.4/30 # 阿里云授权对象（需配置协议/端口/策略）",
    "tencent": "1.2.3.4/30 # 腾讯云来源（需配置协议/端口/策略）"
  }
}
```

**错误响应（统一结构）：**

```json
{
  "error": {
    "code": "EMPTY_IP_LIST",
    "message": "IP list is empty"
  }
}
```

| code | 含义 |
|------|------|
| `INVALID_IP_INPUT` | 请求体非法或无有效 IPv4 |
| `EMPTY_IP_LIST` | ips 与 raw 均为空 |
| `TOO_MANY_IPS` | 超出单次限制（配置 max_ips_per_request） |
| `INTERNAL_ERROR` | 服务异常 |

### CIDR 反向展开（列出所有 IP）

```
POST /v1/cidr/expand
Content-Type: application/json
```

输入多个 CIDR 规则，返回覆盖的所有 IPv4 地址列表（去重、排序）。

**请求体示例：**

```json
{
  "cidrs": ["1.2.3.4/30", "10.0.0.0/31"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `cidrs` | `[]string` | ✅ | 要展开的 CIDR 列表（如 1.2.3.4/30） |

**成功响应示例：**

```json
{
  "cidr_count": 2,
  "ip_count": 6,
  "ips": ["1.2.3.4", "1.2.3.5", "1.2.3.6", "1.2.3.7", "10.0.0.0", "10.0.0.1"]
}
```

| 字段 | 说明 |
|------|------|
| `cidr_count` | 输入 CIDR 条数 |
| `ip_count` | 展开后去重 IP 数 |
| `ips` | 去重、排序后的 IP 列表 |

**错误码（expand 专用）：** `EMPTY_CIDR_LIST`、`INVALID_CIDR`、`TOO_MANY_EXPAND_IPS`（展开后 IP 数超过配置 max_expand_ips，默认 65536）。

### IP 是否在 CIDR 内（Contains）

```
POST /v1/cidr/contains
Content-Type: application/json
```

检查单个 IPv4 地址是否被指定的 CIDR 列表覆盖。

**请求体示例：**

```json
{
  "ip": "1.2.3.5",
  "cidrs": ["1.2.3.4/30", "10.0.0.0/24"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ip` | `string` | ✅ | 要检查的 IPv4 地址 |
| `cidrs` | `[]string` | ✅ | 要匹配的 CIDR 列表 |

**成功响应示例：**

```json
{
  "ip": "1.2.3.5",
  "contained": true,
  "matched_cidr": "1.2.3.4/30"
}
```

| 字段 | 说明 |
|------|------|
| `ip` | 检查的 IP |
| `contained` | 是否被任意一条 CIDR 覆盖 |
| `matched_cidr` | 首个匹配的 CIDR（不匹配时为空） |

**错误码（contains 专用）：** `INVALID_IP_FOR_CHECK`、`EMPTY_CIDR_LIST`。

### CIDR 列表合并（Merge）

```
POST /v1/cidr/merge
Content-Type: application/json
```

输入多个 CIDR 规则，合并为最小 CIDR 集合（先展开为 IP 再聚合）。

**请求体示例：**

```json
{
  "cidrs": ["1.2.3.4/31", "1.2.3.6/31", "10.0.0.0/30"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `cidrs` | `[]string` | ✅ | 要合并的 CIDR 列表 |

**成功响应示例：**

```json
{
  "input_cidr_count": 3,
  "output_cidr_count": 2,
  "cidrs": ["1.2.3.4/30", "10.0.0.0/30"],
  "merge_ratio": 0.33
}
```

| 字段 | 说明 |
|------|------|
| `input_cidr_count` | 输入 CIDR 条数 |
| `output_cidr_count` | 合并后 CIDR 条数 |
| `cidrs` | 合并后的 CIDR 列表 |
| `merge_ratio` | 合并率：1 - output/input |

**错误码（merge 专用）：** `EMPTY_CIDR_LIST`、`INVALID_CIDR`、`TOO_MANY_EXPAND_IPS`（展开后 IP 数超限）。

### 集合运算（Set）

```
POST /v1/cidr/set
Content-Type: application/json
```

对两批 IP 或 CIDR 执行差集（A-B）、交集（A∩B）、并集（A∪B）。

**请求体示例：**

```json
{
  "a": { "ips": ["1.2.3.4", "1.2.3.5"], "cidrs": ["10.0.0.0/30"] },
  "b": { "ips": ["1.2.3.5"], "cidrs": [] },
  "op": "diff",
  "output": "cidrs"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `a` | `object` | ✅ | 集合 A（ips 或 cidrs 至少其一） |
| `b` | `object` | ✅ | 集合 B（ips 或 cidrs 至少其一） |
| `op` | `string` | ✅ | 运算类型：`diff`（A-B）、`intersect`（A∩B）、`union`（A∪B） |
| `output` | `string` | ❌ | 输出类型：`ips`（默认）、`cidrs`（聚合为 CIDR）、`both`（两者都返回） |

**成功响应示例：**

```json
{
  "op": "diff",
  "ip_count": 4,
  "cidrs": ["1.2.3.4/32", "10.0.0.0/30"],
  "cidr_count": 2
}
```

**错误码（set 专用）：** `INVALID_SET_OP`、`EMPTY_SET_INPUT`。

### 列表规范化（Normalize）

```
POST /v1/cidr/normalize
Content-Type: application/json
```

对 IP 或 CIDR 列表进行去重、排序、格式统一。

**请求体示例：**

```json
{
  "ips": ["1.2.3.5", "1.2.3.4", "1.2.3.4"],
  "cidrs": ["10.0.0.0/24", "10.0.0.0/24"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 cidrs 至少其一 | IPv4 地址列表 |
| `cidrs` | `[]string` | 与 ips 至少其一 | CIDR 列表 |

**成功响应示例：**

```json
{
  "ips": ["1.2.3.4", "1.2.3.5"],
  "ip_count": 2,
  "cidrs": ["10.0.0.0/24"],
  "cidr_count": 1
}
```

### ASN 反查（Lookup）

```
POST /v1/asn/lookup
Content-Type: application/json
```

根据 IPv4 地址批量查询 AS 号、机构、国家等（使用 [ip-api.com](http://ip-api.com) 批量接口）。需在配置中开启 `asn.enabled: true`。

**请求体示例（ips）：**

```json
{
  "ips": ["8.8.8.8", "1.1.1.1"]
}
```

**请求体示例（raw 多行/逗号/空格分隔）：**

```json
{
  "raw": "8.8.8.8\n1.1.1.1 114.114.114.114, 223.5.5.5"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 raw 至少其一 | 要查询的 IPv4 地址列表 |
| `raw` | `string` | 与 ips 至少其一 | 多行/逗号/空格分隔的 IP 文本，自动解析、去重 |

**成功响应示例（增强字段）：**

```json
{
  "count": 2,
  "results": [
    {
      "ip": "8.8.8.8",
      "asn": "AS15169",
      "asname": "GOOGLE",
      "org": "Google LLC",
      "isp": "Google LLC",
      "country": "United States",
      "country_code": "US",
      "city": "Mountain View",
      "mobile": false,
      "proxy": false,
      "hosting": true,
      "ok": true
    },
    {
      "ip": "1.1.1.1",
      "asn": "AS13335",
      "asname": "CLOUDFLARENET",
      "org": "Cloudflare, Inc.",
      "isp": "Cloudflare, Inc.",
      "country": "Australia",
      "country_code": "AU",
      "city": "Sydney",
      "mobile": false,
      "proxy": false,
      "hosting": true,
      "ok": true
    }
  ]
}
```

| 字段 | 说明 |
|------|------|
| `count` | 结果条数 |
| `results` | 各 IP 的详细信息 |
| `results[].asname` | AS 名称（需配置 asname 字段） |
| `results[].isp` | ISP 名称（需配置 isp 字段） |
| `results[].country_code` | 国家代码（需配置 countryCode 字段） |
| `results[].city` | 城市（需配置 city 字段） |
| `results[].mobile` | 是否移动网络（需配置 mobile 字段） |
| `results[].proxy` | 是否代理（需配置 proxy 字段） |
| `results[].hosting` | 是否托管/数据中心（需配置 hosting 字段） |
| `results[].ok` | 查询是否成功，失败时见 `note` |

**错误码（ASN 专用）：** `ASN_DISABLED`（未启用）、`ASN_TOO_MANY_IPS`（超单次限制）、`INVALID_IP_INPUT`（无有效 IP）、`ASN_LOOKUP_FAILED`（外部接口失败）。

**导出格式**：支持 `?format=text` 或 `?format=csv`：
- **text**：返回纯文本，每行 `ip\tasn\torg\tcountry`
- **csv**：返回 CSV，表头 `ip,asn,org,country,ok,note`

**说明**：ip-api 免费版限流约 15 次/分钟，单次最多 100 个 IP；本服务默认 `max_ips_per_request: 50`。

### ASN 聚类统计（Stats）

```
POST /v1/asn/stats
Content-Type: application/json
```

输入 IP 列表，按 ASN 聚合统计（count、占比、示例 IP），返回 top N 个 ASN。

**请求体示例：**

```json
{
  "ips": ["8.8.8.8", "8.8.4.4", "1.1.1.1", "1.0.0.1"],
  "top_n": 5,
  "sample_size": 3
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 raw 至少其一 | 要统计的 IPv4 地址列表 |
| `raw` | `string` | 与 ips 至少其一 | 多行/逗号/空格分隔的 IP 文本 |
| `top_n` | `number` | ❌ | 返回 top N 个 ASN（默认 10，最大 100） |
| `sample_size` | `number` | ❌ | 每组示例 IP 数（默认 5） |

**成功响应示例：**

```json
{
  "total_ips": 4,
  "asn_count": 2,
  "top_asns": [
    {
      "asn": "AS15169",
      "org": "Google LLC",
      "country": "United States",
      "count": 2,
      "percent": 50,
      "sample_ips": ["8.8.8.8", "8.8.4.4"]
    },
    {
      "asn": "AS13335",
      "org": "Cloudflare, Inc.",
      "country": "Australia",
      "count": 2,
      "percent": 50,
      "sample_ips": ["1.1.1.1", "1.0.0.1"]
    }
  ]
}
```

### 按 ASN 分组聚合 CIDR（Aggregate）

```
POST /v1/asn/aggregate
Content-Type: application/json
```

输入 IP 列表，按 ASN 分组后各组做 CIDR 聚合，可选返回 iptables/nginx/cloudflare 等格式。

**请求体示例：**

```json
{
  "ips": ["8.8.8.8", "8.8.4.4", "1.1.1.1"],
  "output_formats": ["iptables", "nginx"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 raw 至少其一 | 要聚合的 IPv4 地址列表 |
| `raw` | `string` | 与 ips 至少其一 | 多行/逗号/空格分隔的 IP 文本 |
| `output_formats` | `[]string` | ❌ | 需要返回的格式：cidr、iptables、nginx、cloudflare、aliyun、tencent |

**成功响应示例：**

```json
{
  "total_ips": 3,
  "asn_count": 2,
  "total_cidrs": 3,
  "groups": [
    {
      "asn": "AS15169",
      "org": "Google LLC",
      "country": "United States",
      "ip_count": 2,
      "cidr_count": 2,
      "cidrs": ["8.8.4.4/32", "8.8.8.8/32"],
      "formats": {
        "iptables": "-A INPUT -s 8.8.4.4/32 -j DROP\n-A INPUT -s 8.8.8.8/32 -j DROP",
        "nginx": "deny 8.8.4.4/32;\ndeny 8.8.8.8/32;"
      }
    },
    {
      "asn": "AS13335",
      "org": "Cloudflare, Inc.",
      "country": "Australia",
      "ip_count": 1,
      "cidr_count": 1,
      "cidrs": ["1.1.1.1/32"],
      "formats": {
        "iptables": "-A INPUT -s 1.1.1.1/32 -j DROP",
        "nginx": "deny 1.1.1.1/32;"
      }
    }
  ]
}
```

### ASN 前缀查询（Prefixes）

```
POST /v1/asn/prefixes
Content-Type: application/json
```

输入 AS 号列表，返回各 ASN 宣告的 IPv4（可选 IPv6）前缀列表（使用 BGPView API）。

**请求体示例：**

```json
{
  "asns": ["AS15169", "13335"],
  "include_ipv6": false
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `asns` | `[]string` | ✅ | AS 号列表（支持 "AS15169" 或 "15169" 格式） |
| `include_ipv6` | `bool` | ❌ | 是否包含 IPv6 前缀（默认 false） |

**成功响应示例：**

```json
{
  "count": 2,
  "total_ipv4_prefixes": 150,
  "results": [
    {
      "asn": "AS15169",
      "ipv4_prefixes": ["8.8.4.0/24", "8.8.8.0/24", "..."],
      "ipv4_count": 100,
      "ok": true
    },
    {
      "asn": "AS13335",
      "ipv4_prefixes": ["1.1.1.0/24", "1.0.0.0/24", "..."],
      "ipv4_count": 50,
      "ok": true
    }
  ]
}
```

**错误码（Prefixes 专用）：** `EMPTY_ASN_LIST`（ASN 列表为空）、`ASN_PREFIXES_FAILED`（查询失败）。

**说明**：使用 [BGPView API](https://bgpview.io/) 查询，免费、无需认证，但有速率限制。

### 按 ASN/国家/机构过滤（Filter）

```
POST /v1/asn/filter
Content-Type: application/json
```

输入 IP 列表和过滤条件（ASN、国家、机构），返回满足条件的 IP 子集或聚合为 CIDR。

**请求体示例（保留中国 IP）：**

```json
{
  "ips": ["8.8.8.8", "114.114.114.114", "1.1.1.1", "223.5.5.5"],
  "filter": {
    "countries": ["China", "CN"]
  },
  "output": "cidrs"
}
```

**请求体示例（排除 Google 和 Cloudflare）：**

```json
{
  "raw": "8.8.8.8\n114.114.114.114\n1.1.1.1",
  "filter": {
    "asns": ["AS15169", "AS13335"],
    "exclude": true
  },
  "output": "ips"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ips` | `[]string` | 与 raw 至少其一 | 要过滤的 IPv4 地址列表 |
| `raw` | `string` | 与 ips 至少其一 | 多行/逗号/空格分隔的 IP 文本 |
| `filter.asns` | `[]string` | ❌ | 要匹配的 AS 号列表（任意匹配） |
| `filter.countries` | `[]string` | ❌ | 要匹配的国家/地区（名称或代码，任意匹配） |
| `filter.orgs` | `[]string` | ❌ | 要匹配的机构名称（支持部分匹配） |
| `filter.exclude` | `bool` | ❌ | true=排除匹配的，false=保留匹配的（默认 false） |
| `output` | `string` | ❌ | 输出类型：`ips`（默认）或 `cidrs`（聚合为 CIDR） |

**成功响应示例：**

```json
{
  "input_count": 4,
  "matched_count": 2,
  "output_count": 2,
  "cidrs": ["114.114.114.114/32", "223.5.5.5/32"]
}
```

### 导出 text/csv

**aggregate、expand、merge、asn/lookup** 接口均支持 `?format=text` 或 `?format=csv` 查询参数：

- **format=text**：返回 `Content-Type: text/plain`，每行一个 IP 或 CIDR。
- **format=csv**：返回 `Content-Type: text/csv`，带表头（ip 或 cidr）的 CSV。
- 默认（无 format 或 format=json）：返回 JSON。

**示例：**

```bash
curl "http://localhost:8080/v1/cidr/aggregate?format=text" -X POST -H "Content-Type: application/json" -d '{"ips":["1.2.3.4","1.2.3.5"]}'
# 返回：
# 1.2.3.4/31
```

---

## 开发

### 生成 Swagger 文档

修改接口或注释后：

```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

### 测试

```bash
go test ./...
```

---

## 技术架构

### 分层架构

```
┌─────────────────────────────────────┐
│         HTTP Handler Layer          │  ← Fiber 路由、参数解析、格式化
├─────────────────────────────────────┤
│         Service Layer               │  ← 业务逻辑、编排
├─────────────────────────────────────┤
│    Algorithm + Client Layer         │  ← 核心算法、外部 API
├─────────────────────────────────────┤
│         Utils + Domain              │  ← 工具函数、领域模型
└─────────────────────────────────────┘
```

### 包结构说明

```
internal/
├── algorithm/      # 核心算法（CIDR 聚合、集合运算）
├── asn/            # ASN 客户端（ip-api、BGPView）
├── config/         # 配置加载
├── domain/         # 领域模型（OutputFormat、AggregateMode）
├── dto/            # 请求数据传输对象
├── handler/        # HTTP 处理器（cidr、asn）
├── service/        # 业务服务（cidr_service、asn_service）
└── utils/          # 工具函数（IP、CIDR、验证、格式化）

pkg/response/       # 响应结构（统一格式）
cmd/server/         # 入口（main.go）
configs/            # 配置文件
docs/               # Swagger 生成
api/                # OpenAPI 规范
```

## 项目结构

```
DevOpsKit/
├── api/openapi.yaml         # OpenAPI 描述（与 docs 同源）
├── cmd/server/              # 入口
├── configs/                 # 配置
├── docs/                    # Swagger 生成（swag init）
├── internal/
│   ├── algorithm/           # IP→CIDR 算法（ipv4、relaxed、set）
│   ├── asn/                 # ASN 客户端（ip-api、BGPView）
│   ├── config/              # 配置加载
│   ├── domain/              # 领域模型
│   ├── dto/                 # 请求 DTO（aggregate、expand、asn_*）
│   ├── handler/             # HTTP 接口（cidr、asn）
│   ├── service/             # 业务逻辑（cidr_service、asn_service）
│   └── utils/               # 工具（IP、CIDR、格式化、验证）
├── pkg/response/            # 响应结构（aggregate、asn_*、error）
├── OPTIMIZATION.md          # 优化审查总结
└── 需求文档.md              # 原始需求文档
```

---

## 使用示例

### 场景 1：封禁恶意 IP 并生成防火墙规则

```bash
# 1. 聚合 IP 为 CIDR
curl -X POST http://localhost:8080/v1/cidr/aggregate \
  -H "Content-Type: application/json" \
  -d '{
    "raw": "192.168.1.100\n192.168.1.101\n192.168.1.102",
    "options": {"output_formats": ["iptables", "nginx"]}
  }'

# 2. 直接获取 iptables 规则
curl -X POST "http://localhost:8080/v1/cidr/aggregate?format=text" \
  -H "Content-Type: application/json" \
  -d '{"raw": "恶意IP列表..."}'
```

### 场景 2：分析 IP 来源并按国家分组

```bash
# 1. 查询 IP 的 ASN 信息
curl -X POST http://localhost:8080/v1/asn/lookup \
  -H "Content-Type: application/json" \
  -d '{"ips": ["8.8.8.8", "114.114.114.114", "1.1.1.1"]}'

# 2. 统计 top ASN 分布
curl -X POST http://localhost:8080/v1/asn/stats \
  -H "Content-Type: application/json" \
  -d '{"raw": "访问日志中的IP列表...", "top_n": 10}'

# 3. 按 ASN 分组生成 CIDR 规则
curl -X POST http://localhost:8080/v1/asn/aggregate \
  -H "Content-Type: application/json" \
  -d '{"ips": ["..."], "output_formats": ["cloudflare"]}'
```

### 场景 3：白名单/黑名单过滤

```bash
# 仅保留中国 IP
curl -X POST http://localhost:8080/v1/asn/filter \
  -H "Content-Type: application/json" \
  -d '{
    "raw": "混合IP列表...",
    "filter": {"countries": ["China", "CN"]},
    "output": "cidrs"
  }'

# 排除云服务商 IP
curl -X POST http://localhost:8080/v1/asn/filter \
  -H "Content-Type: application/json" \
  -d '{
    "ips": ["..."],
    "filter": {
      "orgs": ["google", "amazon", "cloudflare"],
      "exclude": true
    }
  }'
```

### 场景 4：查询 CDN 的 IP 段

```bash
# 查询 Cloudflare 的所有 IP 前缀
curl -X POST http://localhost:8080/v1/asn/prefixes \
  -H "Content-Type: application/json" \
  -d '{"asns": ["AS13335"], "include_ipv6": false}'
```

## 最佳实践

### 1. 输入格式
- **小批量**（< 100 个 IP）：使用 `ips` 数组
- **大批量**（日志、文件）：使用 `raw` 多行文本
- **混合使用**：两者可同时提供，自动去重合并

### 2. 性能优化
- **分批处理**：单次最多 10000 个 IP（聚合）或 50 个 IP（ASN）
- **导出格式**：大数据量用 `?format=text` 减少 JSON 序列化开销
- **ASN 查询**：控制频率避免触发 ip-api 限流（15 次/分钟）

### 3. 错误处理
- 检查 `error.code` 确定错误类型
- `ASN_DISABLED`：检查配置 `asn.enabled`
- `TOO_MANY_IPS`：减少单次请求数量
- `ASN_LOOKUP_FAILED`：外部 API 故障，稍后重试

### 4. 安全配置
- 生产环境建议设置更严格的 CORS 策略
- 使用反向代理（Nginx）添加请求限流
- 监控异常请求和 API 滥用

## 非功能性约定

- 聚合单次最大 IP 数：10000（可配置 max_ips_per_request）
- 反向展开单次最大输出 IP 数：65536（可配置 max_expand_ips）
- ASN 查询单次最大 IP 数：50（可配置 asn.max_ips_per_request）
- ASN 前缀查询单次最大 ASN 数：20（硬编码）
- 超时：读写各 3s（可配置）
- 请求体限制：4MB
- 支持幂等调用
