package main

import (
	"community-forum/internal/config"
	"community-forum/internal/handler"
	"community-forum/internal/middleware"
	"community-forum/internal/svc"
	"community-forum/internal/utils"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/forum-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	db, err := utils.InitDB(c.Mysql.DataSource)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	uploadPath := c.Upload.Path
	if uploadPath == "" {
		uploadPath = "./uploads"
	}
	absUploadPath, err := filepath.Abs(uploadPath)
	if err != nil {
		panic(fmt.Sprintf("Failed to get absolute path: %v", err))
	}
	if err := os.MkdirAll(absUploadPath, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create upload directory: %v", err))
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c, db)

	jwtMiddleware := middleware.NewJwtAuthMiddleware(c.Jwt.AccessSecret)

	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    c.Upload.URLPrefix + "/:filename",
		Handler: serveStaticFile(absUploadPath, c.Upload.URLPrefix),
	})

	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodPost,
				Path:    "/api/user/register",
				Handler: handler.RegisterHandler(ctx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/api/user/login",
				Handler: handler.LoginHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/post/list",
				Handler: handler.GetPostListHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/post/detail",
				Handler: handler.GetPostDetailHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/user/info",
				Handler: handler.GetUserInfoHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/comment/list",
				Handler: handler.GetCommentListHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/category/list",
				Handler: handler.GetCategoryListHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/category/tree",
				Handler: handler.GetCategoryTreeHandler(ctx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/category/detail",
				Handler: handler.GetCategoryDetailHandler(ctx),
			},
		},
	)

	server.AddRoutes(
		rest.WithMiddleware(
			jwtMiddleware.Handle,
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/api/user/current",
					Handler: handler.GetCurrentUserHandler(ctx),
				},
				{
					Method:  http.MethodPut,
					Path:    "/api/user/update",
					Handler: handler.UpdateUserInfoHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/post/create",
					Handler: handler.CreatePostHandler(ctx),
				},
				{
					Method:  http.MethodPut,
					Path:    "/api/post/update",
					Handler: handler.UpdatePostHandler(ctx),
				},
				{
					Method:  http.MethodDelete,
					Path:    "/api/post/delete",
					Handler: handler.DeletePostHandler(ctx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/post/count",
					Handler: handler.GetPostCountHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/comment/create",
					Handler: handler.CreateCommentHandler(ctx),
				},
				{
					Method:  http.MethodDelete,
					Path:    "/api/comment/delete",
					Handler: handler.DeleteCommentHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/like/toggle",
					Handler: handler.ToggleLikeHandler(ctx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/upload/config",
					Handler: handler.GetUploadConfigHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/upload/image",
					Handler: handler.UploadImageHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/upload/images",
					Handler: handler.UploadMultipleImagesHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/category/create",
					Handler: handler.CreateCategoryHandler(ctx),
				},
				{
					Method:  http.MethodPut,
					Path:    "/api/category/update",
					Handler: handler.UpdateCategoryHandler(ctx),
				},
				{
					Method:  http.MethodDelete,
					Path:    "/api/category/delete",
					Handler: handler.DeleteCategoryHandler(ctx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/post/top",
					Handler: handler.TogglePostTopHandler(ctx),
				},
			}...,
		),
	)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	fmt.Printf("Upload directory: %s\n", absUploadPath)
	server.Start()
}

func serveStaticFile(uploadPath string, urlPrefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		filename := path[len(urlPrefix)+1:]

		if filename == "" || filename == "/" {
			http.NotFound(w, r)
			return
		}

		if utils.ContainsPathTraversal(filename) {
			http.NotFound(w, r)
			return
		}

		filePath := filepath.Join(uploadPath, filename)
		cleanPath := filepath.Clean(filePath)

		if !utils.IsSubdirectory(uploadPath, cleanPath) {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, cleanPath)
	}
}

func containsPathTraversal(filename string) bool {
	return filename == ".." ||
		len(filename) >= 3 && (filename[:3] == "../" || filename[len(filename)-3:] == "/..") ||
		len(filename) >= 4 && (filename[:4] == "..\\" || filename[len(filename)-4:] == "\\..")
}

func isSubdirectory(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != ".." && !filepath.IsAbs(rel)
}
