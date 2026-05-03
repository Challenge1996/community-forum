package handler

import (
	"community-forum/internal/logic/post"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreatePostHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		var req model.PostCreateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := post.NewCreatePostLogic(r.Context(), svcCtx)
		resp, err := l.CreatePost(userIDStr, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetPostDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postIDStr := r.URL.Query().Get("post_id")
		if postIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少帖子ID"))
			return
		}

		currentUserIDStr := r.Header.Get("X-User-ID")

		l := post.NewGetPostDetailLogic(r.Context(), svcCtx)
		resp, err := l.GetPostDetail(postIDStr, currentUserIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func UpdatePostHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		userRole := r.Header.Get("X-Role")
		postIDStr := r.URL.Query().Get("post_id")
		if postIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少帖子ID"))
			return
		}

		var req model.PostUpdateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := post.NewUpdatePostLogic(r.Context(), svcCtx)
		resp, err := l.UpdatePost(postIDStr, userIDStr, userRole, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func DeletePostHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		userRole := r.Header.Get("X-Role")
		postIDStr := r.URL.Query().Get("post_id")
		if postIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少帖子ID"))
			return
		}

		l := post.NewDeletePostLogic(r.Context(), svcCtx)
		resp, err := l.DeletePost(postIDStr, userIDStr, userRole)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetPostListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pageStr := r.URL.Query().Get("page")
		pageSizeStr := r.URL.Query().Get("page_size")
		userIDStr := r.URL.Query().Get("user_id")
		status := r.URL.Query().Get("status")
		categoryIDStr := r.URL.Query().Get("category_id")
		sortBy := r.URL.Query().Get("sort_by")

		page := 1
		pageSize := 10

		if pageStr != "" {
			if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
				page = p
			}
		}
		if pageSizeStr != "" {
			if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
				pageSize = ps
			}
		}

		req := &model.PageReq{
			Page:     page,
			PageSize: pageSize,
		}

		l := post.NewGetPostListLogic(r.Context(), svcCtx)
		resp, err := l.GetPostList(req, userIDStr, status, categoryIDStr, sortBy)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetPostCountHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		l := post.NewGetPostCountLogic(r.Context(), svcCtx)
		resp, err := l.GetPostCount(userIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func TogglePostTopHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		userRole := r.Header.Get("X-Role")

		var req model.PostTopReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := post.NewTogglePostTopLogic(r.Context(), svcCtx)
		resp, err := l.TogglePostTop(&req, userRole)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
