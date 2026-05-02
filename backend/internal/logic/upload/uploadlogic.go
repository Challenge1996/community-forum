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
	Key      string `json:"key,omitempty"`
	Hash     string `json:"hash,omitempty"`
}

func (l *UploadImageLogic) UploadImage(file *multipart.FileHeader) (*model.Response, error) {
	storageType := l.svcCtx.Config.Upload.StorageType
	if storageType == "" {
		storageType = "local"
	}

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

	var resp *UploadImageResp

	if storageType == "qiniu" && utils.IsQiniuEnabled(&utils.QiniuConfig{
		AccessKey: l.svcCtx.Config.Qiniu.AccessKey,
		SecretKey: l.svcCtx.Config.Qiniu.SecretKey,
		Bucket:    l.svcCtx.Config.Qiniu.Bucket,
		Domain:    l.svcCtx.Config.Qiniu.Domain,
	}) {
		qiniuConfig := &utils.QiniuConfig{
			AccessKey:   l.svcCtx.Config.Qiniu.AccessKey,
			SecretKey:   l.svcCtx.Config.Qiniu.SecretKey,
			Bucket:      l.svcCtx.Config.Qiniu.Bucket,
			Domain:      l.svcCtx.Config.Qiniu.Domain,
			TokenExpire: l.svcCtx.Config.Qiniu.TokenExpire,
		}

		result, err := utils.UploadFileToQiniu(file, qiniuConfig)
		if err != nil {
			l.Logger.Errorf("上传到七牛云失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "上传失败: "+err.Error()), err
		}

		resp = &UploadImageResp{
			URL:      result.URL,
			Filename: result.Filename,
			Size:     result.Fsize,
			Type:     file.Header.Get("Content-Type"),
			Key:      result.Key,
			Hash:     result.Hash,
		}

		l.Logger.Infof("七牛云上传成功: url=%s, key=%s", result.URL, result.Key)
	} else {
		result, err := utils.SaveFile(file, uploadConfig)
		if err != nil {
			l.Logger.Errorf("保存文件失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "上传失败"), err
		}

		resp = &UploadImageResp{
			URL:      result.URL,
			Filename: result.Filename,
			Size:     result.Size,
			Type:     result.Type,
		}

		l.Logger.Infof("本地上传成功: url=%s", result.URL)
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
	storageType := l.svcCtx.Config.Upload.StorageType
	if storageType == "" {
		storageType = "local"
	}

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

	qiniuConfig := &utils.QiniuConfig{
		AccessKey:   l.svcCtx.Config.Qiniu.AccessKey,
		SecretKey:   l.svcCtx.Config.Qiniu.SecretKey,
		Bucket:      l.svcCtx.Config.Qiniu.Bucket,
		Domain:      l.svcCtx.Config.Qiniu.Domain,
		TokenExpire: l.svcCtx.Config.Qiniu.TokenExpire,
	}

	useQiniu := storageType == "qiniu" && utils.IsQiniuEnabled(qiniuConfig)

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

		var resp *UploadImageResp

		if useQiniu {
			result, err := utils.UploadFileToQiniu(file, qiniuConfig)
			if err != nil {
				l.Logger.Errorf("上传到七牛云失败: %v, 文件名: %s", err, file.Filename)
				failedCount++
				errors = append(errors, file.Filename+": 上传失败")
				continue
			}

			resp = &UploadImageResp{
				URL:      result.URL,
				Filename: result.Filename,
				Size:     result.Fsize,
				Type:     file.Header.Get("Content-Type"),
				Key:      result.Key,
				Hash:     result.Hash,
			}
		} else {
			result, err := utils.SaveFile(file, uploadConfig)
			if err != nil {
				l.Logger.Errorf("保存文件失败: %v, 文件名: %s", err, file.Filename)
				failedCount++
				errors = append(errors, file.Filename+": 上传失败")
				continue
			}

			resp = &UploadImageResp{
				URL:      result.URL,
				Filename: result.Filename,
				Size:     result.Size,
				Type:     result.Type,
			}
		}

		successCount++
		images = append(images, resp)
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
