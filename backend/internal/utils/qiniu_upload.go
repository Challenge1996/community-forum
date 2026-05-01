package utils

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/qiniu/go-sdk/v7/storagev2/credentials"
	"github.com/qiniu/go-sdk/v7/storagev2/uptoken"
)

type QiniuConfig struct {
	AccessKey   string
	SecretKey   string
	Bucket      string
	Domain      string
	TokenExpire int64
}

type QiniuUploadToken struct {
	UpToken     string `json:"up_token"`
	Domain      string `json:"domain"`
	Bucket      string `json:"bucket"`
	TokenExpire int64  `json:"token_expire"`
}

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func GetQiniuUploadToken(config *QiniuConfig) (*QiniuUploadToken, error) {
	if config.AccessKey == "" || config.SecretKey == "" || config.Bucket == "" {
		return nil, fmt.Errorf("七牛云配置不完整")
	}

	mac := credentials.NewCredentials(config.AccessKey, config.SecretKey)

	expire := config.TokenExpire
	if expire <= 0 {
		expire = 3600
	}

	putPolicy, err := uptoken.NewPutPolicy(config.Bucket, time.Now().Add(time.Duration(expire)*time.Second))
	if err != nil {
		return nil, fmt.Errorf("生成上传策略失败: %w", err)
	}

	upToken, err := uptoken.NewSigner(putPolicy, mac).GetUpToken(context.Background())
	if err != nil {
		return nil, fmt.Errorf("生成上传凭证失败: %w", err)
	}

	return &QiniuUploadToken{
		UpToken:     upToken,
		Domain:      config.Domain,
		Bucket:      config.Bucket,
		TokenExpire: expire,
	}, nil
}

func BuildQiniuImageURL(domain, key string) string {
	if domain == "" || key == "" {
		return ""
	}

	domain = strings.TrimSuffix(domain, "/")
	return fmt.Sprintf("%s/%s", domain, key)
}

func GetQiniuFileExtension(contentType string) string {
	if ext, ok := allowedImageTypes[contentType]; ok {
		return ext
	}
	return ""
}

func IsQiniuEnabled(config *QiniuConfig) bool {
	return config != nil &&
		config.AccessKey != "" &&
		config.SecretKey != "" &&
		config.Bucket != "" &&
		config.Domain != ""
}
