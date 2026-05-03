package testhelper

import (
	"community-forum/internal/config"
	"community-forum/internal/model"
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var TestDB *gorm.DB

func SetupTestDB() {
	if TestDB != nil {
		return
	}

	var err error
	TestDB, err = gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}

	err = TestDB.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Post{},
		&model.Comment{},
		&model.Like{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate test database: %v", err)
	}
}

func CleanupTestDB() {
	if TestDB != nil {
		sqlDB, err := TestDB.DB()
		if err == nil {
			sqlDB.Close()
		}
		TestDB = nil
	}
}

func ClearTable(table interface{}) {
	if TestDB != nil {
		TestDB.Where("1 = 1").Delete(table)
	}
}

func CreateTestUser() *model.User {
	user := &model.User{
		Username:     "testuser",
		Nickname:     "Test User",
		PasswordHash: "hashedpassword",
		Role:         "user",
		Status:       "active",
	}
	TestDB.Create(user)
	return user
}

func CreateTestAdmin() *model.User {
	user := &model.User{
		Username:     "admin",
		Nickname:     "Admin User",
		PasswordHash: "hashedpassword",
		Role:         "admin",
		Status:       "active",
	}
	TestDB.Create(user)
	return user
}

func CreateTestCategory(name, slug string, parentID int64) *model.Category {
	category := &model.Category{
		ParentID:    parentID,
		Name:        name,
		Slug:        slug,
		Description: "Test category description",
		Status:      "active",
	}
	TestDB.Create(category)
	return category
}

func CreateTestPost(userID, categoryID int64, title, content string) *model.Post {
	post := &model.Post{
		UserID:     userID,
		CategoryID: categoryID,
		Title:      title,
		Content:    content,
		Status:     "published",
	}
	TestDB.Create(post)
	return post
}

func GetTestConfig() config.Config {
	return config.Config{
		Mysql: struct{ DataSource string }{
			DataSource: "",
		},
		Jwt: struct {
			AccessSecret string
			AccessExpire int64
		}{
			AccessSecret: "test-secret-key",
			AccessExpire: 3600,
		},
	}
}

func RemoveTestFile(filename string) {
	os.Remove(filename)
}
