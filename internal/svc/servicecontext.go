// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"shortener/internal/config"
	"shortener/internal/limiter"
	"shortener/model"
	"shortener/sequence"
	"time"

	"github.com/zeromicro/go-zero/core/bloom"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config            config.Config
	ShortUrlModel     model.ShortUrlMapModel
	Sequence          sequence.Sequence
	ShortUrlBlackList map[string]struct{}
	Redis             *redis.Redis
	//bloom filter
	BloomFilter *bloom.Filter
	//rate limiters
	ConvertLimiter       *limiter.RedisFixedWindowLimiter
	CustomConvertLimiter *limiter.RedisFixedWindowLimiter
	ShowLimiter          *limiter.RedisFixedWindowLimiter
	ShowCodeLimiter      *limiter.RedisFixedWindowLimiter
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysql := sqlx.NewMysql(c.ShortUrlDB.DSN)
	//sequenceConn := sqlx.NewMysql(c.Sequence.DSN)
	newRedis, err := redis.NewRedis(c.Redis)
	list := c.ShortUrlBlackList
	m := make(map[string]struct{})
	for _, s := range list {
		m[s] = struct{}{}
	}
	//初始化布隆过滤器
	//初始化redisBitSet
	//newRedis, err := redis.NewRedis(c.Redis, func(r *redis.Redis) {
	//	r.Type = redis.NodeType
	//})
	//if err != nil {
	//	logx.Errorw("redis new failed", logx.LogField{Key: "err", Value: err.Error()})
	//}
	//声明一个bitSet,并初始化
	BloomFilter := bloom.New(newRedis, "bloom_Filter", 20*(1<<20))
	//初始化布隆过滤器（因为是内存版本的，所以需要在服务启动时初始化，将数据同步到内存中）
	if err != nil {
		logx.Errorw("redis new failed", logx.LogField{Key: "err", Value: err.Error()})
	}
	convertLimit := c.RateLimit.ConvertPerMinute
	customConvertLimit := c.RateLimit.CustomConvertPerMinute
	showLimit := c.RateLimit.ShowPerMinute
	showCodeLimit := c.RateLimit.ShowPerCodeMinute
	limitPrefix := c.RateLimit.Prefix
	if limitPrefix == "" {
		limitPrefix = "camellia:shortener:ratelimit"
	}
	return &ServiceContext{
		Config:        c,
		ShortUrlModel: model.NewShortUrlMapModel(mysql, c.CacheRedis),
		//Sequence:          sequence.NewMySQL(sequenceConn),
		Sequence:          sequence.NewRedis(newRedis),
		ShortUrlBlackList: m,
		Redis:             newRedis,
		BloomFilter:          BloomFilter,
		ConvertLimiter:       limiter.NewRedisFixedWindowLimiter(newRedis, limitPrefix+":convert", convertLimit, time.Minute),
		CustomConvertLimiter: limiter.NewRedisFixedWindowLimiter(newRedis, limitPrefix+":customconvert", customConvertLimit, time.Minute),
		ShowLimiter:          limiter.NewRedisFixedWindowLimiter(newRedis, limitPrefix+":show", showLimit, time.Minute),
		ShowCodeLimiter:      limiter.NewRedisFixedWindowLimiter(newRedis, limitPrefix+":showcode", showCodeLimit, time.Minute),
	}
}
