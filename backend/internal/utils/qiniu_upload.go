package utils

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/go-sdk/v7/storagev2/credentials"
	"github.com/qiniu/go-sdk/v7/storagev2/http_client"
	"github.com/qiniu/go-sdk/v7/storagev2/uploader"
	"github.com/qiniu/go-sdk/v7/storagev2/uptoken"
)

type QiniuConfig struct {
	AccessKey   string
	SecretKey   string
	Bucket      string
	Domain      string
	TokenExpire int64
}

type QiniuUploadResult struct {
	Key      string `json:"key"`
	Hash     string `json:"hash"`
	Fsize    int64  `json:"fsize"`
	Bucket   string `json:"bucket"`
	URL      string `json:"url"`
	Filename string `json:"filename"`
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

func getFileExtension(filename string, contentType string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext != "" {
		return ext
	}
	if ext, ok := allowedImageTypes[contentType]; ok {
		return ext
	}
	return ".jpg"
}

func generateQiniuKey(filename string, contentType string) string {
	ext := getFileExtension(filename, contentType)
	timestamp := time.Now().Format("20060102")
	uuidStr := strings.Replace(uuid.New().String(), "-", "", -1)
	return fmt.Sprintf("images/%s/%s%s", timestamp, uuidStr[:16], ext)
}

func saveToTempFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer src.Close()

	ext := getFileExtension(file.Filename, file.Header.Get("Content-Type"))
	tempFile, err := os.CreateTemp("", "qiniu-upload-*"+ext)
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer tempFile.Close()

	_, err = io.Copy(tempFile, src)
	if err != nil {
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("复制文件失败: %w", err)
	}

	return tempFile.Name(), nil
}

func UploadFileToQiniu(file *multipart.FileHeader, config *QiniuConfig) (*QiniuUploadResult, error) {
	if config.AccessKey == "" || config.SecretKey == "" || config.Bucket == "" || config.Domain == "" {
		return nil, fmt.Errorf("七牛云配置不完整")
	}

	cred := credentials.NewCredentials(config.AccessKey, config.SecretKey)

	expire := config.TokenExpire
	if expire <= 0 {
		expire = 3600
	}

	putPolicy, err := uptoken.NewPutPolicy(config.Bucket, time.Now().Add(time.Duration(expire)*time.Second))
	if err != nil {
		return nil, fmt.Errorf("生成上传策略失败: %w", err)
	}

	key := generateQiniuKey(file.Filename, file.Header.Get("Content-Type"))

	tempFilePath, err := saveToTempFile(file)
	if err != nil {
		return nil, err
	}
	defer os.Remove(tempFilePath)

	upManager := uploader.NewUploadManager(&uploader.UploadManagerOptions{
		Options: http_client.Options{
			Credentials: cred,
		},
	})

	upSigner := uptoken.NewSigner(putPolicy, cred)

	err = upManager.UploadFile(context.Background(), tempFilePath, &uploader.ObjectOptions{
		BucketName: config.Bucket,
		ObjectName: &key,
		UpToken:    upSigner,
		FileName:   key,
	}, nil)

	if err != nil {
		return nil, fmt.Errorf("%s******************上传到七牛云失败: %w", key, err)
	}

	url := BuildQiniuImageURL(config.Domain, key)

	return &QiniuUploadResult{
		Key:      key,
		Hash:     "",
		Fsize:    file.Size,
		Bucket:   config.Bucket,
		URL:      url,
		Filename: file.Filename,
	}, nil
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
