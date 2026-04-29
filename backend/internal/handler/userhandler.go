package handler

import (
	"community-forum/internal/logic/user"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"encoding/json"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.UserRegisterReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := user.NewRegisterLogic(r.Context(), svcCtx)
		resp, err := l.Register(&req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.UserLoginReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := user.NewLoginLogic(r.Context(), svcCtx)
		resp, err := l.Login(&req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetCurrentUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		l := user.NewGetCurrentUserLogic(r.Context(), svcCtx)
		resp, err := l.GetCurrentUser(userIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.URL.Query().Get("user_id")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少用户ID"))
			return
		}

		l := user.NewGetUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.GetUserInfo(userIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func UpdateUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		var req model.UserUpdateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := user.NewUpdateUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.UpdateUserInfo(userIDStr, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
