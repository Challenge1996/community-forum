package handler

import (
	"community-forum/internal/logic/upload"
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"mime/multipart"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUploadConfigHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			httpx.OkJson(w, model.ErrorResponse(model.StatusUnauthorized, "未授权访问"))
			return
		}

		l := upload.NewGetQiniuTokenLogic(r.Context(), svcCtx)
		resp, err := l.GetUploadConfig()
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}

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

		possibleFields := []string{"file", "image", "avatar", "cover_image", "coverImage"}
		var header *multipart.FileHeader

		for _, field := range possibleFields {
			if file, h, err := r.FormFile(field); err == nil {
				header = h
				file.Close()
				break
			}
		}

		if header == nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "请选择要上传的图片"))
			return
		}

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
		possibleFields := []string{"file", "files", "image", "images"}
		var allFiles []*multipart.FileHeader

		for _, field := range possibleFields {
			if files, ok := form.File[field]; ok && len(files) > 0 {
				allFiles = append(allFiles, files...)
			}
		}

		if len(allFiles) == 0 {
			httpx.OkJson(w, model.ErrorResponse(model.StatusBadRequest, "请选择要上传的图片"))
			return
		}

		l := upload.NewUploadMultipleImagesLogic(r.Context(), svcCtx)
		resp, err := l.UploadMultipleImages(allFiles)
		if err != nil {
			httpx.OkJson(w, model.ErrorResponse(model.StatusInternalError, err.Error()))
			return
		}
		httpx.OkJson(w, resp)
	}
}
