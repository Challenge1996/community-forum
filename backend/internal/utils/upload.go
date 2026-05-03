package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var defaultAllowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

type UploadConfig struct {
	UploadPath   string
	MaxSize      int64
	AllowedTypes []string
	URLPrefix    string
}

type UploadResult struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	Type     string `json:"type"`
}

func DefaultUploadConfig() *UploadConfig {
	allowedTypes := make([]string, 0, len(defaultAllowedTypes))
	for t := range defaultAllowedTypes {
		allowedTypes = append(allowedTypes, t)
	}

	return &UploadConfig{
		UploadPath:   "./uploads",
		MaxSize:      10 * 1024 * 1024,
		AllowedTypes: allowedTypes,
		URLPrefix:    "/uploads",
	}
}

func ValidateFile(file *multipart.FileHeader, config *UploadConfig) error {
	if file.Size > config.MaxSize {
		return fmt.Errorf("文件大小超过限制，最大允许 %d MB", config.MaxSize/(1024*1024))
	}

	contentType := file.Header.Get("Content-Type")
	if !isAllowedType(contentType, config.AllowedTypes) {
		return fmt.Errorf("不支持的文件类型: %s", contentType)
	}

	return nil
}

func isAllowedType(contentType string, allowedTypes []string) bool {
	for _, t := range allowedTypes {
		if t == contentType {
			return true
		}
	}
	return false
}

func GetFileExtension(contentType string) string {
	if ext, ok := defaultAllowedTypes[contentType]; ok {
		return ext
	}
	return ""
}

func GenerateUniqueFilename(originalName string, contentType string) string {
	ext := GetFileExtension(contentType)
	if ext == "" {
		ext = filepath.Ext(originalName)
	}

	hash := md5.New()
	hash.Write([]byte(fmt.Sprintf("%s_%d", originalName, time.Now().UnixNano())))
	hashStr := hex.EncodeToString(hash.Sum(nil))

	return fmt.Sprintf("%s%s", hashStr, ext)
}

func SaveFile(file *multipart.FileHeader, config *UploadConfig) (*UploadResult, error) {
	if err := os.MkdirAll(config.UploadPath, 0755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %w", err)
	}

	filename := GenerateUniqueFilename(file.Filename, file.Header.Get("Content-Type"))
	filePath := filepath.Join(config.UploadPath, filename)

	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}

	urlPrefix := strings.TrimSuffix(config.URLPrefix, "/")
	url := fmt.Sprintf("%s/%s", urlPrefix, filename)

	return &UploadResult{
		Filename: filename,
		URL:      url,
		Size:     file.Size,
		Type:     file.Header.Get("Content-Type"),
	}, nil
}

func DeleteFile(filename string, config *UploadConfig) error {
	filePath := filepath.Join(config.UploadPath, filename)
	
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("删除文件失败: %w", err)
	}

	return nil
}

func GetFilenameFromURL(url string, config *UploadConfig) string {
	urlPrefix := strings.TrimSuffix(config.URLPrefix, "/")
	return strings.TrimPrefix(url, urlPrefix+"/")
}

func IsSubdirectory(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}

func ContainsPathTraversal(filename string) bool {
	if strings.Contains(filename, "..") {
		return true
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		return true
	}
	return false
}
