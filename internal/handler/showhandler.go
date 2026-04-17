// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"
	"strings"

	"shortener/internal/logic"
	"shortener/internal/svc"
	"shortener/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ShowHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShowRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewShowLogic(r.Context(), svcCtx)
		resp, err := l.Show(&req)
		if err != nil {
			if strings.Contains(err.Error(), "过于频繁") {
				w.WriteHeader(http.StatusTooManyRequests)
				httpx.OkJsonCtx(r.Context(), w, map[string]any{"code": 429, "msg": err.Error()})
				return
			}
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			http.Redirect(w, r, resp.LongUrl, http.StatusFound)
		}
	}
}
