package upload

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/utils"
	"context"
	"fmt"
	"mime/multipart"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadImageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadImageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadImageLogic {
	return &UploadImageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UploadImageResp struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Type     string `json:"type"`
}

func (l *UploadImageLogic) UploadImage(file *multipart.FileHeader) (*model.Response, error) {
	uploadConfig := &utils.UploadConfig{
		UploadPath:   l.svcCtx.Config.Upload.Path,
		MaxSize:      l.svcCtx.Config.Upload.MaxSize,
		AllowedTypes: l.svcCtx.Config.Upload.AllowedTypes,
		URLPrefix:    l.svcCtx.Config.Upload.URLPrefix,
	}

	if err := utils.ValidateFile(file, uploadConfig); err != nil {
		l.Logger.Errorf("文件验证失败: %v", err)
		return model.ErrorResponse(model.StatusBadRequest, err.Error()), nil
	}

	result, err := utils.SaveFile(file, uploadConfig)
	if err != nil {
		l.Logger.Errorf("保存文件失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "上传失败"), err
	}

	resp := &UploadImageResp{
		URL:      result.URL,
		Filename: result.Filename,
		Size:     result.Size,
		Type:     result.Type,
	}

	return model.SuccessResponse(resp), nil
}

type UploadMultipleImagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadMultipleImagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadMultipleImagesLogic {
	return &UploadMultipleImagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UploadMultipleImagesResp struct {
	Success int                `json:"success"`
	Failed  int                `json:"failed"`
	Images  []*UploadImageResp `json:"images"`
	Errors  []string           `json:"errors,omitempty"`
}

func (l *UploadMultipleImagesLogic) UploadMultipleImages(files []*multipart.FileHeader) (*model.Response, error) {
	uploadConfig := &utils.UploadConfig{
		UploadPath:   l.svcCtx.Config.Upload.Path,
		MaxSize:      l.svcCtx.Config.Upload.MaxSize,
		AllowedTypes: l.svcCtx.Config.Upload.AllowedTypes,
		URLPrefix:    l.svcCtx.Config.Upload.URLPrefix,
	}

	maxFiles := l.svcCtx.Config.Upload.MaxFiles
	if maxFiles <= 0 {
		maxFiles = 9
	}

	if len(files) > maxFiles {
		return model.ErrorResponse(model.StatusBadRequest, fmt.Sprintf("一次最多上传%d张图片", maxFiles)), nil
	}

	var successCount int
	var failedCount int
	var images []*UploadImageResp
	var errors []string

	for _, file := range files {
		if err := utils.ValidateFile(file, uploadConfig); err != nil {
			l.Logger.Errorf("文件验证失败: %v, 文件名: %s", err, file.Filename)
			failedCount++
			errors = append(errors, file.Filename+": "+err.Error())
			continue
		}

		result, err := utils.SaveFile(file, uploadConfig)
		if err != nil {
			l.Logger.Errorf("保存文件失败: %v, 文件名: %s", err, file.Filename)
			failedCount++
			errors = append(errors, file.Filename+": 上传失败")
			continue
		}

		successCount++
		images = append(images, &UploadImageResp{
			URL:      result.URL,
			Filename: result.Filename,
			Size:     result.Size,
			Type:     result.Type,
		})
	}

	resp := &UploadMultipleImagesResp{
		Success: successCount,
		Failed:  failedCount,
		Images:  images,
		Errors:  errors,
	}

	if failedCount > 0 && successCount == 0 {
		return model.ErrorResponse(model.StatusBadRequest, "所有图片上传失败"), nil
	}

	return model.SuccessResponse(resp), nil
}
