package handler

import (
	"community-forum/internal/logic/upload"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UploadImageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "解析表单数据失败"))
			return
		}

		file, header, err := r.FormFile("image")
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "请选择要上传的图片"))
			return
		}
		defer file.Close()

		l := upload.NewUploadImageLogic(r.Context(), svcCtx)
		resp, err := l.UploadImage(header)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

func UploadMultipleImagesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		err := r.ParseMultipartForm(50 << 20)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "解析表单数据失败"))
			return
		}

		form := r.MultipartForm
		files := form.File["images"]

		if len(files) == 0 {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "请选择要上传的图片"))
			return
		}

		l := upload.NewUploadMultipleImagesLogic(r.Context(), svcCtx)
		resp, err := l.UploadMultipleImages(files)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
