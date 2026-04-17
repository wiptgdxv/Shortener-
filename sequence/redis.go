package sequence

import (
	"shortener/pkg/key"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Redis struct {
	rds *redis.Redis
}

func NewRedis(rds *redis.Redis) Sequence {
	return &Redis{rds: rds}
}
func (r *Redis) Next() (uint64, error) {
	seq, err := r.rds.Incr(key.RedisBuzzerKey)
	if err != nil {
		logx.Errorw("redis incr failed", logx.LogField{Key: "err", Value: err.Error()})
		return 0, err
	}
	return uint64(seq), nil
}
