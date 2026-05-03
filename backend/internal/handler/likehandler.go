package handler

import (
	"community-forum/internal/logic/like"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"encoding/json"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ToggleLikeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		var req model.LikeReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := like.NewToggleLikeLogic(r.Context(), svcCtx)
		resp, err := l.ToggleLike(userIDStr, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
