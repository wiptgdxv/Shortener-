package handler

import (
	"context"
	"net/http"
	"strings"

	"shortener/internal/logic"
	"shortener/internal/svc"
	"shortener/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/rest/httpx"
)
func CustomConvertHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CustomConvertRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if err := validator.New().StructCtx(r.Context(), &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		ctx := withClientIP(r)
		l := logic.NewConvertLogic(ctx, svcCtx)
		resp, err := l.CustomConvert(&req)
		if err != nil {
			if strings.Contains(err.Error(), "过于频繁") {
				w.WriteHeader(http.StatusTooManyRequests)
				httpx.OkJsonCtx(ctx, w, map[string]any{"code": 429, "msg": err.Error()})
				return
			}
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		httpx.OkJsonCtx(ctx, w, resp)
	}
}

func withClientIP(r *http.Request) context.Context {
	ctx := r.Context()
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	xrip := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	remoteAddr := strings.TrimSpace(r.RemoteAddr)
	ctx = context.WithValue(ctx, "X-Forwarded-For", xff)
	ctx = context.WithValue(ctx, "X-Real-IP", xrip)
	ctx = context.WithValue(ctx, "RemoteAddr", remoteAddr)
	return ctx
}
