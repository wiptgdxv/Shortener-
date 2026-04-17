// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"database/sql"
	"errors"
	"shortener/internal/svc"
	"shortener/internal/types"
	"shortener/pkg/url"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	Err404 = errors.New("404")
)

type ShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShowLogic {
	return &ShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/*
下方为使用redis缓存来加锁防止缓存击穿

	func (l *ShowLogic) Show(req *types.ShowRequest) (resp *types.ShowResponse, err error) {
		// todo: add your logic here and delete this line
		//查看短链接
		path, err := url.BasePath(req.ShortUrl)
		if err != nil {
			return nil, errors.New("没有获取到有效路径")
		}
		//从redis中获取长链接
		response, err2, done := l.getLongUrlFromCache(err, path)
		if done {
			return response, err2
		}
		//通过短链接查询长链接
		shortUrl, err := l.getLongUrlFromDB(path)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errors.New("404")
			}
			logx.Errorw("shortUrlModel.FindOneBySurl failed", logx.LogField{Key: "err", Value: err})
			return nil, err
		}
		//将长链接缓存到redis
		if err = l.setLongUrlToCache(path, shortUrl.Lurl.String); err != nil {
			logx.Errorw("setLongUrlToCache failed", logx.LogField{Key: "err", Value: err})
		}
		//重定向返回
		return &types.ShowResponse{
			LongUrl: shortUrl.Lurl.String,
		}, nil
	}

	func (l *ShowLogic) getLongUrlFromCache(err error, path string) (*types.ShowResponse, error, bool) {
		rds := l.svcCtx.Redis
		get, err := rds.Get(path)
		if err != nil {
			return nil, errors.New("redis get failed"), true
		} else {
			if get == "" {
				return nil, nil, false
			}
			return &types.ShowResponse{
				LongUrl: get,
			}, nil, true
		}
	}

	func (l *ShowLogic) getLongUrlFromDB(path string) (shortUrl *model.ShortUrlMap, err error) {
		shortUrl, err = l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{
			String: path,
			Valid:  true,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errors.New("404")
			}
			logx.Errorw("shortUrlModel.FindOneBySurl failed", logx.LogField{Key: "err", Value: err})
			return nil, err
		}
		return
	}

	func (l *ShowLogic) setLongUrlToCache(path string, longUrl string) error {
		return l.svcCtx.Redis.Set(path, longUrl)
	}
*/

func (l *ShowLogic) Show(req *types.ShowRequest) (resp *types.ShowResponse, err error) {
	// todo: add your logic here and delete this line
	// if !l.svcCtx.ShowLimiter.Allow("show:global") {
	// 	logx.Infow("rate limit blocked", logx.LogField{Key: "route", Value: "/:shortUrl"}, logx.LogField{Key: "scope", Value: "show:global"}, logx.LogField{Key: "shortUrl", Value: req.ShortUrl})
	// 	return nil, errors.New("访问过于频繁，请稍后再试")
	// }
	//查看短链接
	exists, err := l.svcCtx.BloomFilter.Exists([]byte(req.ShortUrl))
	if err != nil {
		logx.Errorw("bloomFilter.Exists failed", logx.LogField{Key: "err", Value: err})
	}
	if !exists {
		return nil, Err404
	}
	path, err := url.BasePath(req.ShortUrl)
	if err != nil {
		return nil, errors.New("没有获取到有效路径")
	}
	// scope := "show:code:" + path
	// if !l.svcCtx.ShowCodeLimiter.Allow(scope) {
	// 	logx.Infow("rate limit blocked", logx.LogField{Key: "route", Value: "/:shortUrl"}, logx.LogField{Key: "scope", Value: scope}, logx.LogField{Key: "shortCode", Value: path})
	// 	return nil, errors.New("访问过于频繁，请稍后再试")
	// }
	//通过短链接查询长链接 方法内部进行了redis缓存而且为了避免出现缓存击穿问题，采用了singleflight模式(内部使用锁来防止缓存击穿问题，让来的第一个请求去查询数据库，其他请求都在等待，当
	//第一个请求完成时共享数据然后返回)
	shortUrl, err := l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{
		String: path,
		Valid:  true,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, Err404
		}
		logx.Errorw("shortUrlModel.FindOneBySurl failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}
	if shortUrl.ExpiresAt.Valid && shortUrl.ExpiresAt.Time.Before(time.Now()) {
		return nil, Err404
	}
	//重定向返回
	return &types.ShowResponse{
		LongUrl: shortUrl.Lurl.String,
	}, nil
}
