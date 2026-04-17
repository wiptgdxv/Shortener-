package limiter

import (
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// RedisFixedWindowLimiter 使用 Redis 实现固定窗口限流。
//
// key 结构：prefix:scope:bucket
// - prefix: 业务前缀（区分不同模块）
// - scope : 具体限流维度（如 show:global、show:code:abc）
// - bucket: 时间窗口桶（按 window 对时间戳取整）
//
// 例如：window=60s 时，同一分钟请求会命中同一个 bucket。
// 当 bucket 切换（新一分钟）时，计数自动进入新窗口。
type RedisFixedWindowLimiter struct {
	redis  *redis.Redis
	prefix string
	limit  int
	window time.Duration
}

// NewRedisFixedWindowLimiter 创建 Redis 固定窗口限流器。
// - limit <= 0 时默认 60
// - window <= 0 时默认 1 分钟
func NewRedisFixedWindowLimiter(rds *redis.Redis, prefix string, limit int, window time.Duration) *RedisFixedWindowLimiter {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RedisFixedWindowLimiter{
		redis:  rds,
		prefix: prefix,
		limit:  limit,
		window: window,
	}
}

// Allow 判断当前 scope 是否允许访问。
//
// 返回值：
// - true  : 允许访问
// - false : 触发限流
//
// 逻辑：
// 1) 计算当前窗口 bucket，并拼出 Redis key；
// 2) 使用 INCR 原子自增计数；
// 3) 若是窗口内第一次访问（count==1），设置过期时间为 window+2 秒；
// 4) count <= limit 则放行，否则拒绝。
//
// 容错策略：
// - Redis 不可用或 INCR 出错时，默认放行（避免因限流组件故障影响主流程可用性）。
func (l *RedisFixedWindowLimiter) Allow(scope string) bool {
	if l.redis == nil {
		return true
	}

	// 计算固定窗口桶：当前 Unix 时间 / 窗口秒数。
	bucket := time.Now().Unix() / int64(l.window.Seconds())
	key := fmt.Sprintf("%s:%s:%d", l.prefix, scope, bucket)

	count, err := l.redis.Incr(key)
	if err != nil {
		return true
	}

	// 新窗口首次命中时设置过期，避免 key 长期堆积。
	if count == 1 {
		_ = l.redis.Expire(key, int(l.window.Seconds())+2)
	}

	return int(count) <= l.limit
}
