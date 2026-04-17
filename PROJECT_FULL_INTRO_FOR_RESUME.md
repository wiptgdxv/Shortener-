# 短链接系统全量项目说明（简历/面试可用）

> 项目名称：`shortener`  
> 项目类型：后端服务 / 链路跳转服务 / 工程化实践项目  
> 技术方向：Go 微服务、缓存与限流、短链编码、可观测性

---

## 1. 项目定位与业务目标

该项目是一个基于 **Go + go-zero** 实现的短链接系统，提供：

- 长链接转短链接（系统生成短码）
- 自定义短码创建
- 短链访问与 302 跳转
- 可选过期时间（秒级传参）
- 过期短码复用
- 多维度限流保护（全局 / 按 IP / 按短码）
- 布隆过滤器拦截无效短码
- Nginx + GoAccess 实时访问分析

适合作为“高并发读场景 + 基础风控 + 性能优化”类项目写入简历。

---

## 2. 技术栈与中间件

- **语言**：Go
- **框架**：go-zero（REST、模型层缓存能力）
- **数据库**：MySQL
- **缓存/计数**：Redis
- **反向代理**：Nginx
- **日志看板**：GoAccess（实时 HTML 面板）
- **参数校验**：go-playground/validator

---

## 3. 项目目录结构（覆盖全项目）

```text
shortener - 副本/
├─ shortener.go                       # 程序入口，加载配置并启动 go-zero REST 服务
├─ shortener.api                      # API 协议定义（goctl 生成代码来源）
├─ go.mod / go.sum                    # 依赖管理
├─ README.md                          # 快速搭建与运行说明
├─ PROJECT_SUMMARY.md                 # 简版项目介绍
├─ PRINCIPLE_GUIDE.md                 # 原理说明（项目内文档）
├─ etc/
│  └─ shortener-api.yaml              # 服务配置（DB/Redis/限流/黑名单/Base62 等）
├─ internal/
│  ├─ config/config.go                # 配置结构体定义
│  ├─ svc/servicecontext.go           # 依赖注入（model/redis/bloom/limiter/sequence）
│  ├─ types/types.go                  # API 请求响应结构（由 goctl 生成）
│  ├─ handler/
│  │  ├─ routes.go                    # 路由注册
│  │  ├─ converthandler.go            # /convert 处理器
│  │  ├─ customconverthandler.go      # /convert/custom 处理器
│  │  └─ showhandler.go               # /:shortUrl 跳转处理器
│  ├─ logic/
│  │  ├─ convertlogic.go              # 核心业务：普通短链 + 自定义短链
│  │  └─ showlogic.go                 # 核心业务：短链查询与重定向
│  └─ limiter/
│     └─ redis_fixedwindow.go         # Redis 固定窗口限流器
├─ model/
│  ├─ vars.go                         # model 层错误变量（ErrNotFound）
│  ├─ shorturlmapmodel_gen.go         # goctl 生成：short_url_map 基础 CRUD + 缓存
│  ├─ shorturlmapmodel.go             # 自定义扩展：过期短码复用方法
│  ├─ sequencemodel_gen.go            # goctl 生成：sequence 表模型
│  └─ sequencemodel.go                # sequence 模型扩展壳
├─ sequence/
│  ├─ sequence.go                     # 发号器接口
│  ├─ redis.go                        # Redis Incr 发号实现（当前启用）
│  └─ mysql.go                        # MySQL 发号实现（保留，当前注释）
├─ pkg/
│  ├─ base62/base62.go                # base62 编码/解码
│  ├─ md5/md5.go                      # 长链 md5 计算
│  ├─ url/url.go                      # URL 解析工具（取 path base）
│  ├─ connect/connect.go              # URL 可达性探测（HEAD->GET）
│  └─ key/redis_key.go                # Redis Key 常量定义
├─ sql/
│  ├─ short_url_map.sql               # 核心映射表 DDL
│  └─ sequence.sql                    # 序列表 DDL
└─ deploy/
   ├─ nginx-shortener.conf            # Nginx 反向代理 + access log 配置示例
   └─ run-goaccess-realtime.ps1       # GoAccess 实时报表启动脚本（Windows）
```

---

## 4. 接口设计

定义文件：`shortener.api`

### 4.1 生成普通短链
- **POST** `/convert`
- 入参：
  - `longUrl`（必填，URL）
  - `expireSeconds`（可选，>0 表示设置过期时间）
- 出参：
  - `shortUrl`
  - `expireAt`（RFC3339，未设置时为空字符串）

### 4.2 生成自定义短链
- **POST** `/convert/custom`
- 入参：
  - `longUrl`（必填，URL）
  - `customCode`（必填，2~11 位字母数字）
  - `expireSeconds`（可选）
- 出参：
  - `shortUrl`
  - `expireAt`

### 4.3 短链访问跳转
- **GET** `/:shortUrl`
- 成功：302 跳转到长链接
- 失败：404 / 429 / 其他业务错误

---

## 5. 核心业务流程

## 5.1 普通短链转换（`Convert`）

主流程（`internal/logic/convertlogic.go`）：

1. 全局限流（`ConvertLimiter`）
2. 解析 URL path base（避免短链再转短链）
3. 校验长链接可访问性（`pkg/connect`）
4. 计算长链 MD5，并按 MD5 查重（避免一条长链重复创建）
5. 按 `surl` 判断是否为“短链套短链”
6. 发号（Redis Incr）
7. base62 编码得到短码，过滤黑名单词
8. 计算过期时间并落库（`short_url_map`）
9. 将短码写入布隆过滤器
10. 返回 `shortDomain + / + code`

## 5.2 自定义短链转换（`CustomConvert`）

主流程：

1. 按 IP 限流（每分钟上限）
2. 校验 `expireSeconds >= 0`
3. 校验长链接可达
4. 校验自定义短码不在黑名单
5. **先查 code 是否存在**
   - 存在：判断过期
     - 未过期：返回“已被使用”
     - 已过期：调用 `ReuseExpiredBySurl` 条件更新复用
   - 不存在：直接插入新记录
6. 写入布隆过滤器
7. 返回短链

该流程的价值：保证“可复用但不抢占”，并对并发复用场景进行保护。

## 5.3 短链访问与跳转（`Show`）

主流程（`internal/logic/showlogic.go`）：

1. 全局访问限流
2. 布隆过滤器快速判断短码是否可能存在
   - 不存在直接返回 404，减少 DB 压力
3. 提取短码 path
4. 按短码维度限流（防刷单码）
5. 查询 `short_url_map`
6. 若记录已过期，返回 404
7. Handler 层执行 302 重定向

---

## 6. 数据模型设计

## 6.1 `short_url_map`（核心表）
字段关键点：
- `lurl`：长链接
- `md5`：长链 MD5（唯一）
- `surl`：短码（唯一）
- `expires_at`：过期时间，`NULL` 表示永久有效

索引/约束：
- `UNIQUE(md5)`：同一长链默认只保留一条映射
- `UNIQUE(surl)`：保证短码唯一

## 6.2 `sequence`（MySQL 发号保留方案）
- 当前项目实际使用 Redis 发号
- MySQL 发号表保留为兼容/演示方案

---

## 7. 关键工程能力与实现亮点

1. **短码生成可配置**
   - Base62 字符集可通过配置注入，便于规避敏感字符或风格化短码。

2. **多层防护**
   - 参数校验（validator）
   - URL 可达性校验（HEAD -> GET 降级）
   - 敏感词黑名单过滤
   - 限流保护（全局、按 IP、按短码）

3. **读路径优化**
   - go-zero model 缓存能力
   - 布隆过滤器拦截明显不存在的短码

4. **并发一致性控制**
   - 过期短码复用通过条件更新（`where expires_at < now`）规避并发抢占问题。

5. **可观测性**
   - Nginx access log 结构化字段
   - GoAccess 实时面板观察流量、状态码（含 429）趋势

---

## 8. 配置项说明（`etc/shortener-api.yaml`）

- 服务地址：`Host` / `Port`
- MySQL：`ShortUrlDB.DSN`
- Redis：`Redis`
- 缓存：`CacheRedis`
- Base62 字符集：`Base62`
- 黑名单：`ShortUrlBlackList`
- 短链域名：`ShortDomain`
- 限流参数：
  - `ConvertPerMinute`
  - `CustomConvertPerMinute`
  - `ShowPerMinute`
  - `ShowPerCodeMinute`
  - `Prefix`

> 注意：当前仓库中的示例配置含本地账号口令，实际部署建议改为环境变量/密钥管理。

---

## 9. 部署与运行方式

## 9.1 本地启动
1. 创建 MySQL 表（`sql/*.sql`）
2. 启动 Redis
3. 配置 `etc/shortener-api.yaml`
4. 执行：

```bash
go mod tidy
go run shortener.go -f etc/shortener-api.yaml
```

## 9.2 Nginx + GoAccess
- 使用 `deploy/nginx-shortener.conf` 反向代理服务并记录访问日志
- 通过 `deploy/run-goaccess-realtime.ps1` 启动实时看板

---

## 10. 典型请求示例

## 10.1 自定义短链创建

```json
{
  "longUrl": "https://www.qq.com",
  "customCode": "promo1",
  "expireSeconds": 120
}
```

成功返回：

```json
{
  "shortUrl": "camellia.com/promo1",
  "expireAt": "2026-04-12T16:40:00+08:00"
}
```

---

## 11. 你可以写进简历的版本（可直接复制）

## 11.1 一句话版
- 基于 Go + go-zero 独立开发短链接系统，支持普通/自定义短链、过期复用、302 跳转、多维限流与实时访问分析。

## 11.2 专业版（3~4 条）
- 设计并实现短链接核心服务，覆盖短链生成、自定义短码、过期控制与跳转链路，基于 MySQL+Redis 完成长短链映射管理。  
- 实现全局/按 IP/按短码三级限流（Redis 固定窗口），在高频访问场景下有效抑制恶意请求，限流命中返回 429。  
- 引入布隆过滤器与 go-zero 缓存能力优化查询路径，减少无效数据库访问，提升读请求性能与系统稳定性。  
- 在过期短码复用场景中采用条件更新控制并发一致性，降低并发抢占导致的数据冲突风险。  

## 11.3 面试扩展点（可讲）
- 为什么选择固定窗口限流而非令牌桶/滑动窗口
- 布隆过滤器误判率与容量参数如何评估
- 过期复用在高并发下如何进一步升级为“事务 + 分布式锁”
- 自定义短码安全（敏感词、保留词、风控规则）如何扩展

---

## 12. 后续可迭代方向（如需在简历写“优化中”）

- 增加 PV/UV 统计、来源分析（Referer、UA、地区）
- 增加后台管理台（短链查询、失效、续期、风控）
- 支持多租户与配额隔离
- 支持灰度限流策略（动态阈值）
- 增加单元测试、压测报告、容器化部署（Docker/K8s）

---

## 13. 项目价值总结

该项目不仅覆盖了“短链接”基础能力，还体现了后端工程中的关键能力：

- 高并发入口治理（限流）
- 数据一致性（过期复用并发控制）
- 性能优化（缓存 + 布隆过滤器）
- 可观测性（Nginx + GoAccess）
- 可配置与可扩展架构（ServiceContext + 模块化目录）

对于简历来说，这属于“**可讲架构、可讲性能、可讲稳定性**”的一类后端项目。