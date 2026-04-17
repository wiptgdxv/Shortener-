# 短链接项目说明（可用于简历）

## 项目简介
基于 **Go + go-zero** 实现的短链接服务，支持普通短链生成、自定义短链、短链跳转、过期控制、限流与访问统计。

## 技术栈
- Go 1.26+
- go-zero
- MySQL
- Redis
- Nginx
- GoAccess

## 核心功能
1. **短链生成**
   - `POST /convert`
   - 支持传入 `longUrl`、`expireSeconds`
2. **自定义短链生成**
   - `POST /convert/custom`
   - 支持自定义 `customCode`
   - 支持设置过期时间 `expireSeconds`
3. **短链跳转**
   - `GET /:shortUrl`
   - 命中后返回 302 跳转
4. **过期机制**
   - 以 MySQL `expires_at` 作为过期判定依据
   - 过期短码允许复用（在并发下做一致性保护）

## 限流能力
- `POST /convert`：全局每分钟限流（配置项）
- `POST /convert/custom`：**按 IP 每分钟 3 次**
- `GET /:shortUrl`：
  - 全局每分钟限流
  - 单短码每分钟限流
- 限流命中返回 **HTTP 429**

## 一致性与可靠性
- 自定义短码“过期复用”场景中，使用条件更新（乐观并发思路）避免并发抢占导致重复复用。
- 布隆过滤器用于快速拦截不存在短码，减少无效数据库查询。

## 可观测性
- 接入 Nginx access log
- GoAccess 实时看板可查看状态码分布（含 429）与路径访问趋势

## 接口示例
### 自定义短链创建
`POST /convert/custom`

```json
{
  "longUrl": "https://www.qq.com",
  "customCode": "promo1",
  "expireSeconds": 120
}
```

### 成功返回示例
```json
{
  "shortUrl": "camellia.com/promo1",
  "expireAt": "2026-04-12T16:40:00+08:00"
}
```

## 简历描述参考
- 负责设计并实现短链接核心服务，支持自定义短码、过期控制与 302 跳转。
- 构建分层限流体系（全局 / 按 IP / 按短码），限流命中返回 429 并在 GoAccess 看板可视化。
- 优化过期短码复用的一致性，采用条件更新降低并发冲突风险。
- 结合 Redis 与布隆过滤器优化读路径，减少无效查询并提升服务稳定性。
