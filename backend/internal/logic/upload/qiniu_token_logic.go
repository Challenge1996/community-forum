package upload

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/utils"
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetQiniuTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetQiniuTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetQiniuTokenLogic {
	return &GetQiniuTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

type UploadConfigResp struct {
	StorageType string                     `json:"storage_type"`
	Qiniu       *utils.QiniuUploadToken     `json:"qiniu,omitempty"`
	Local       *LocalUploadConfig          `json:"local,omitempty"`
}

type LocalUploadConfig struct {
	UploadURL   string   `json:"upload_url"`
	MaxSize     int64    `json:"max_size"`
	AllowedTypes []string `json:"allowed_types"`
	MaxFiles    int      `json:"max_files"`
}

func (l *GetQiniuTokenLogic) GetUploadConfig() (*model.Response, error) {
	storageType := l.svcCtx.Config.Upload.StorageType
	if storageType == "" {
		storageType = "local"
	}

	resp := &UploadConfigResp{
		StorageType: storageType,
	}

	switch storageType {
	case "qiniu":
		if !utils.IsQiniuEnabled(&utils.QiniuConfig{
			AccessKey: l.svcCtx.Config.Qiniu.AccessKey,
			SecretKey: l.svcCtx.Config.Qiniu.SecretKey,
			Bucket:    l.svcCtx.Config.Qiniu.Bucket,
			Domain:    l.svcCtx.Config.Qiniu.Domain,
		}) {
			l.Logger.Errorf("七牛云配置不完整")
			return model.ErrorResponse(model.StatusInternalError, "七牛云配置不完整"), nil
		}

		qiniuConfig := &utils.QiniuConfig{
			AccessKey:   l.svcCtx.Config.Qiniu.AccessKey,
			SecretKey:   l.svcCtx.Config.Qiniu.SecretKey,
			Bucket:      l.svcCtx.Config.Qiniu.Bucket,
			Domain:      l.svcCtx.Config.Qiniu.Domain,
			TokenExpire: l.svcCtx.Config.Qiniu.TokenExpire,
		}

		token, err := utils.GetQiniuUploadToken(qiniuConfig)
		if err != nil {
			l.Logger.Errorf("获取七牛云上传凭证失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "获取上传凭证失败"), nil
		}

		resp.Qiniu = token

	case "local":
		resp.Local = &LocalUploadConfig{
			UploadURL:    "/api/upload/image",
			MaxSize:      l.svcCtx.Config.Upload.MaxSize,
			AllowedTypes: l.svcCtx.Config.Upload.AllowedTypes,
			MaxFiles:     l.svcCtx.Config.Upload.MaxFiles,
		}

	default:
		return model.ErrorResponse(model.StatusBadRequest, "不支持的存储类型"), nil
	}

	return model.SuccessResponse(resp), nil
}
