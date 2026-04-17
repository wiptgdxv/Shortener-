package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ShortUrlMapModel = (*customShortUrlMapModel)(nil)

type (
	// ShortUrlMapModel is an interface to be customized, add more methods here,
	// and implement the added methods in customShortUrlMapModel.
	ShortUrlMapModel interface {
		shortUrlMapModel
		ReuseExpiredBySurl(ctx context.Context, surl, longURL, md5sum string, expiresAt sql.NullTime, now time.Time) (bool, error)
	}

	customShortUrlMapModel struct {
		*defaultShortUrlMapModel
	}
)

// NewShortUrlMapModel returns a model for the database table.
func NewShortUrlMapModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) ShortUrlMapModel {
	return &customShortUrlMapModel{
		defaultShortUrlMapModel: newShortUrlMapModel(conn, c, opts...),
	}
}

func (m *customShortUrlMapModel) ReuseExpiredBySurl(ctx context.Context, surl, longURL, md5sum string, expiresAt sql.NullTime, now time.Time) (bool, error) {
	old, err := m.FindOneBySurl(ctx, sql.NullString{String: surl, Valid: true})
	if err == ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !old.ExpiresAt.Valid || !old.ExpiresAt.Time.Before(now) {
		return false, nil
	}

	idKey := fmt.Sprintf("%s%v", cacheZeroDbShortUrlMapIdPrefix, old.Id)
	md5Key := fmt.Sprintf("%s%v", cacheZeroDbShortUrlMapMd5Prefix, old.Md5)
	surlKey := fmt.Sprintf("%s%v", cacheZeroDbShortUrlMapSurlPrefix, old.Surl)

	res, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set `lurl`=?, `md5`=?, `expires_at`=? where `id`=? and `expires_at` is not null and `expires_at` < ?", m.table)
		return conn.ExecCtx(ctx, query,
			sql.NullString{String: longURL, Valid: true},
			sql.NullString{String: md5sum, Valid: true},
			expiresAt,
			old.Id,
			now,
		)
	}, idKey, md5Key, surlKey)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
