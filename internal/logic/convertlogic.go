// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"shortener/internal/svc"
	"shortener/internal/types"
	"shortener/model"
	"shortener/pkg/base62"
	"shortener/pkg/connect"
	"shortener/pkg/md5"
	"shortener/pkg/url"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConvertLogic) formatExpireAt(expireAt time.Time) string {
	if expireAt.IsZero() {
		return ""
	}
	return expireAt.Format(time.RFC3339)
}

func clientIPFromContext(ctx context.Context) string {
	if ctx == nil {
		return "unknown"
	}
	v := ctx.Value("X-Forwarded-For")
	if vv, ok := v.(string); ok && strings.TrimSpace(vv) != "" {
		parts := strings.Split(vv, ",")
		ip := strings.TrimSpace(parts[0])
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	v = ctx.Value("X-Real-IP")
	if vv, ok := v.(string); ok && strings.TrimSpace(vv) != "" {
		ip := strings.TrimSpace(vv)
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	v = ctx.Value("RemoteAddr")
	if vv, ok := v.(string); ok && strings.TrimSpace(vv) != "" {
		host, _, err := net.SplitHostPort(strings.TrimSpace(vv))
		if err == nil && net.ParseIP(host) != nil {
			return host
		}
		if net.ParseIP(vv) != nil {
			return vv
		}
	}
	return "unknown"
}

// Convert 长链接转到短链接
func (l *ConvertLogic) Convert(req *types.ConvertRequest) (resp *types.ConvertResponse, err error) {
	// todo: add your logic here and delete this line
	// if !l.svcCtx.ConvertLimiter.Allow("convert:global") {
	// 	logx.Infow("rate limit blocked", logx.LogField{Key: "route", Value: "/convert"}, logx.LogField{Key: "scope", Value: "convert:global"})
	// 	return nil, errors.New("请求过于频繁，请稍后再试")
	// }
	//1.拿到长链接,判断是否存在
	longUrl := req.LongUrl
	shortUrlModel := l.svcCtx.ShortUrlModel
	//拿到url中短链接部分
	basePath, err := url.BasePath(longUrl)
	if err != nil {
		logx.Errorw("url.BasePath failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}
	//1.1 判断是否存在 validate 校验失败,此判断在handler层已做
	//1.2 判断是否为有效URL
	if !connect.Get(longUrl) {
		return nil, errors.New("无效链接")
	}
	//1.3 判断是否已转过短链接
	//1.3.1 转换为MD5值
	sum := md5.Sum([]byte(longUrl))
	//1.3.2 MD5查询数据库是否存在
	_, err = shortUrlModel.FindOneByMd5(l.ctx, sql.NullString{
		String: sum,
		Valid:  true,
	})
	if err == nil {
		return nil, errors.New("此链接已存在短链接映射")
	}
	//1.4 判断是否为短链接重复转，避免循环转
	//首先转为对应的短链接
	_, err = shortUrlModel.FindOneBySurl(l.ctx, sql.NullString{
		String: basePath,
		Valid:  true,
	})
	if err == nil {
		return nil, errors.New("此链接已经是短链接")
	}
	//2.取号
	//短链接
	var encode string
	for {
		seq, err := l.svcCtx.Sequence.Next()
		if err != nil {
			logx.Errorw("sequence.Next failed", logx.LogField{Key: "err", Value: err})
			return nil, err
		}
		//3.转短链接
		encode = base62.Encode(seq)
		//防止转换出来的有特殊词
		if _, ok := l.svcCtx.ShortUrlBlackList[encode]; !ok {
			logx.Errorw("短链接存在敏感词，重新取号", logx.LogField{Key: "seq", Value: seq})
			break
		}
	}
	var expireAt time.Time
	var expiresAt sql.NullTime
	if req.ExpireSeconds > 0 {
		expireAt = time.Now().Add(time.Duration(req.ExpireSeconds) * time.Second)
		expiresAt = sql.NullTime{Time: expireAt, Valid: true}
	}

	//4.将长短链接的的映射关系存储到数据库中
	_, err = shortUrlModel.Insert(l.ctx, &model.ShortUrlMap{
		Lurl: sql.NullString{
			String: longUrl,
			Valid:  true,
		},
		Md5: sql.NullString{
			String: sum,
			Valid:  true,
		},
		Surl: sql.NullString{
			String: encode,
			Valid:  true,
		},
		ExpiresAt: expiresAt,
	})
	if err != nil {
		logx.Errorw("shortUrlModel.Insert failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}
	//生成的短链接加到布隆过滤器中
	if err = l.svcCtx.BloomFilter.Add([]byte(encode)); err != nil {
		logx.Errorw("bloomFilter.Add failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}

	resp = &types.ConvertResponse{
		ShortUrl: l.svcCtx.Config.ShortDomain + "/" + encode,
		ExpireAt: l.formatExpireAt(expireAt),
	}
	return resp, nil
}

func (l *ConvertLogic) CustomConvert(req *types.CustomConvertRequest) (resp *types.CustomConvertResponse, err error) {
	// ip := clientIPFromContext(l.ctx)
	// scope := "customconvert:ip:" + ip
	// if !l.svcCtx.CustomConvertLimiter.Allow(scope) {
	// 	logx.Infow("rate limit blocked", logx.LogField{Key: "route", Value: "/convert/custom"}, logx.LogField{Key: "scope", Value: scope}, logx.LogField{Key: "ip", Value: ip})
	// 	return nil, errors.New("自定义短链创建过于频繁，每个 IP 每分钟最多 3 次")
	// }
	if req.ExpireSeconds < 0 {
		return nil, errors.New("expireSeconds 不能小于0")
	}
	if !connect.Get(req.LongUrl) {
		return nil, errors.New("无效链接")
	}

	surl := strings.TrimSpace(req.CustomCode)
	if _, ok := l.svcCtx.ShortUrlBlackList[surl]; ok {
		return nil, errors.New("自定义短链接包含敏感词")
	}

	longUrl := req.LongUrl
	sum := md5.Sum([]byte(longUrl))
	shortUrlModel := l.svcCtx.ShortUrlModel

	var expireAt time.Time
	var expiresAt sql.NullTime
	if req.ExpireSeconds > 0 {
		expireAt = time.Now().Add(time.Duration(req.ExpireSeconds) * time.Second)
		expiresAt = sql.NullTime{Time: expireAt, Valid: true}
	}
	now := time.Now()

	// 1) 先判断是否存在
	exist, findErr := shortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: surl, Valid: true})
	if findErr == nil {
		// 2) 存在再判断是否过期
		if !exist.ExpiresAt.Valid || !exist.ExpiresAt.Time.Before(now) {
			return nil, errors.New("自定义短链接已被使用")
		}

		// 3) 已过期：复用该 code（更新原记录）
		reused, reuseErr := shortUrlModel.ReuseExpiredBySurl(l.ctx, surl, longUrl, sum, expiresAt, now)
		if reuseErr != nil {
			return nil, reuseErr
		}
		if !reused {
			return nil, errors.New("自定义短链接复用失败，请重试")
		}
	} else {
		if !errors.Is(findErr, model.ErrNotFound) && !errors.Is(findErr, sql.ErrNoRows) {
			return nil, findErr
		}

		// 4) 不存在直接用（新建）
		_, err = shortUrlModel.Insert(l.ctx, &model.ShortUrlMap{
			Lurl:      sql.NullString{String: longUrl, Valid: true},
			Md5:       sql.NullString{String: sum, Valid: true},
			Surl:      sql.NullString{String: surl, Valid: true},
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return nil, err
		}
	}

	if err = l.svcCtx.BloomFilter.Add([]byte(surl)); err != nil {
		logx.Errorw("bloomFilter.Add failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}
	return &types.CustomConvertResponse{
		ShortUrl: l.svcCtx.Config.ShortDomain + "/" + surl,
		ExpireAt: l.formatExpireAt(expireAt),
	}, nil
}
