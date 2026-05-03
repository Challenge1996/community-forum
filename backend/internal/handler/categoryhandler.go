package handler

import (
	"community-forum/internal/logic/category"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"encoding/json"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateCategoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get("X-Role")
		if userRole != "admin" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusForbidden, "只有管理员可以创建分类"))
			return
		}

		var req model.CategoryCreateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := category.NewCreateCategoryLogic(r.Context(), svcCtx)
		resp, err := l.CreateCategory(&req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetCategoryListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		onlyActive := r.URL.Query().Get("status") != "all"

		l := category.NewGetCategoryListLogic(r.Context(), svcCtx)
		resp, err := l.GetCategoryList(onlyActive)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetCategoryTreeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := category.NewGetCategoryTreeLogic(r.Context(), svcCtx)
		resp, err := l.GetCategoryTree()
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func GetCategoryDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categoryIDStr := r.URL.Query().Get("category_id")
		if categoryIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少分类ID"))
			return
		}

		l := category.NewGetCategoryDetailLogic(r.Context(), svcCtx)
		resp, err := l.GetCategoryDetail(categoryIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func UpdateCategoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get("X-Role")
		if userRole != "admin" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusForbidden, "只有管理员可以更新分类"))
			return
		}

		categoryIDStr := r.URL.Query().Get("category_id")
		if categoryIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少分类ID"))
			return
		}

		var req model.CategoryUpdateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "参数解析失败"))
			return
		}

		l := category.NewUpdateCategoryLogic(r.Context(), svcCtx)
		resp, err := l.UpdateCategory(categoryIDStr, &req)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func DeleteCategoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get("X-Role")
		if userRole != "admin" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusForbidden, "只有管理员可以删除分类"))
			return
		}

		categoryIDStr := r.URL.Query().Get("category_id")
		if categoryIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "缺少分类ID"))
			return
		}

		l := category.NewDeleteCategoryLogic(r.Context(), svcCtx)
		resp, err := l.DeleteCategory(categoryIDStr)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
