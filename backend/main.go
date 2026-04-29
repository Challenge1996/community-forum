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

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c, db)

	jwtMiddleware := middleware.NewJwtAuthMiddleware(c.Jwt.AccessSecret)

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
			}...,
		),
	)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
