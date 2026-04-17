package url

import (
	"errors"
	"net/url"
	"path"

	"github.com/zeromicro/go-zero/core/logx"
)

func BasePath(longurl string) (string, error) {
	u, err := url.Parse(longurl)
	if err != nil {
		logx.Errorw("url.BasePath error", logx.LogField{Key: "err", Value: err})
		return "", errors.New("没有获取到有效路径")
	}
	return path.Base(u.Path), nil
}
