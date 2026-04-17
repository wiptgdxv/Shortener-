// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Redis      redis.RedisConf
	ShortUrlDB struct {
		DSN string
	}
	Sequence struct {
		DSN string
	}
	Base62            string
	ShortUrlBlackList []string
	ShortDomain       string
	CacheRedis        cache.CacheConf
	RateLimit struct {
		ConvertPerMinute       int
		CustomConvertPerMinute int
		ShowPerMinute          int
		ShowPerCodeMinute      int
		Prefix                 string
	}
}
