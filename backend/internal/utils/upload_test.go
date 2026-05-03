package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetFileExtension(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		expected    string
	}{
		{"JPEG", "image/jpeg", ".jpg"},
		{"PNG", "image/png", ".png"},
		{"GIF", "image/gif", ".gif"},
		{"WEBP", "image/webp", ".webp"},
		{"Unknown", "image/unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetFileExtension(tt.contentType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGenerateUniqueFilename(t *testing.T) {
	originalName := "test.jpg"
	contentType := "image/jpeg"

	filename1 := GenerateUniqueFilename(originalName, contentType)
	filename2 := GenerateUniqueFilename(originalName, contentType)

	assert.NotEmpty(t, filename1)
	assert.NotEmpty(t, filename2)
	assert.NotEqual(t, filename1, filename2, "Each call should generate a unique filename")
	assert.Contains(t, filename1, ".jpg")
}

func TestGenerateUniqueFilenameWithUnknownType(t *testing.T) {
	originalName := "test.png"
	contentType := "image/unknown"

	filename := GenerateUniqueFilename(originalName, contentType)
	assert.NotEmpty(t, filename)
	assert.Contains(t, filename, ".png")
}

func TestIsSubdirectory(t *testing.T) {
	tests := []struct {
		name     string
		parent   string
		child    string
		expected bool
	}{
		{"Same directory", "/tmp/uploads", "/tmp/uploads", true},
		{"Child directory", "/tmp/uploads", "/tmp/uploads/images", true},
		{"Deep child directory", "/tmp/uploads", "/tmp/uploads/images/2024", true},
		{"Parent directory", "/tmp/uploads", "/tmp", false},
		{"Sibling directory", "/tmp/uploads", "/tmp/downloads", false},
		{"Path traversal 1", "/tmp/uploads", "/tmp/uploads/../etc", false},
		{"Path traversal 2", "/tmp/uploads", "/tmp/uploads/../../etc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsSubdirectory(tt.parent, tt.child)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestContainsPathTraversal(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected bool
	}{
		{"Normal filename", "image.jpg", false},
		{"Filename with dot", "image.test.jpg", false},
		{"Path traversal - double dot", "..", true},
		{"Path traversal - contains ..", "../image.jpg", true},
		{"Path traversal - middle ..", "images/../image.jpg", true},
		{"Path traversal - end ..", "images/..", true},
		{"Contains slash", "images/image.jpg", true},
		{"Contains backslash", "images\\image.jpg", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ContainsPathTraversal(tt.filename)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDefaultUploadConfig(t *testing.T) {
	config := DefaultUploadConfig()

	assert.Equal(t, "./uploads", config.UploadPath)
	assert.Equal(t, int64(10*1024*1024), config.MaxSize)
	assert.Equal(t, "/uploads", config.URLPrefix)
	assert.Len(t, config.AllowedTypes, 4)

	expectedTypes := []string{"image/jpeg", "image/png", "image/gif", "image/webp"}
	for _, et := range expectedTypes {
		assert.Contains(t, config.AllowedTypes, et)
	}
}

func TestGetFilenameFromURL(t *testing.T) {
	config := &UploadConfig{
		URLPrefix: "/uploads",
	}

	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{"Normal URL", "/uploads/abc123.jpg", "abc123.jpg"},
		{"URL with subpath", "/uploads/images/abc123.jpg", "images/abc123.jpg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetFilenameFromURL(tt.url, config)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsAllowedType(t *testing.T) {
	allowedTypes := []string{"image/jpeg", "image/png", "image/gif"}

	tests := []struct {
		name        string
		contentType string
		expected    bool
	}{
		{"Allowed type - JPEG", "image/jpeg", true},
		{"Allowed type - PNG", "image/png", true},
		{"Allowed type - GIF", "image/gif", true},
		{"Disallowed type - WEBP", "image/webp", false},
		{"Disallowed type - text", "text/plain", false},
		{"Empty type", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAllowedType(tt.contentType, allowedTypes)
			assert.Equal(t, tt.expected, result)
		})
	}
}
