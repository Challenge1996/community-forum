package handler

import (
	"community-forum/internal/logic/comment"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		var req model.CommentCreateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := comment.NewCreateCommentLogic(r.Context(), svcCtx)
		resp, err := l.CreateComment(userIDStr, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func DeleteCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		userRole := r.Header.Get("X-Role")
		commentIDStr := r.URL.Query().Get("comment_id")
		if commentIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少评论ID"))
			return
		}

		l := comment.NewDeleteCommentLogic(r.Context(), svcCtx)
		resp, err := l.DeleteComment(commentIDStr, userIDStr, userRole)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetCommentListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postIDStr := r.URL.Query().Get("post_id")
		if postIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少帖子ID"))
			return
		}

		pageStr := r.URL.Query().Get("page")
		pageSizeStr := r.URL.Query().Get("page_size")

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

		currentUserIDStr := r.Header.Get("X-User-ID")

		l := comment.NewGetCommentListLogic(r.Context(), svcCtx)
		resp, err := l.GetCommentList(postIDStr, req, currentUserIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
