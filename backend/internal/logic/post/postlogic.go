package post

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"context"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type CreatePostLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *CreatePostLogic) CreatePost(userIDStr string, req *model.PostCreateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	status := req.Status
	if status == "" {
		status = "published"
	}

	post := &model.Post{
		UserID:     userID,
		Title:      req.Title,
		Content:    req.Content,
		CoverImage: req.CoverImage,
		Images:     req.Images,
		Status:     status,
	}

	if err := l.svcCtx.DB.Create(post).Error; err != nil {
		l.Logger.Errorf("创建帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "创建帖子失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"post_id": post.ID,
		"message": "发布成功",
	}), nil
}

type GetPostDetailLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
}

func NewGetPostDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostDetailLogic {
	return &GetPostDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPostDetailLogic) GetPostDetail(postIDStr string, currentUserIDStr string) (*model.Response, error) {
	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的帖子ID"), nil
	}

	var post model.Post
	if err := l.svcCtx.DB.Preload("Author").First(&post, postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
		}
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if post.Status == "deleted" {
		return model.ErrorResponse(model.StatusNotFound, "帖子已删除"), nil
	}

	l.svcCtx.DB.Model(&post).Update("view_count", gorm.Expr("view_count + ?", 1))

	isLiked := false
	if currentUserIDStr != "" {
		currentUserID, _ := strconv.ParseInt(currentUserIDStr, 10, 64)
		var count int64
		l.svcCtx.DB.Model(&model.Like{}).Where("user_id = ? AND target_type = ? AND target_id = ?", currentUserID, "post", postID).Count(&count)
		isLiked = count > 0
	}

	author := &model.UserInfo{}
	if post.Author != nil {
		author.ID = post.Author.ID
		author.Username = post.Author.Username
		author.Nickname = post.Author.Nickname
		author.Avatar = post.Author.Avatar
		author.Role = post.Author.Role
	}

	resp := &model.PostDetailResp{
		ID:           post.ID,
		UserID:       post.UserID,
		Title:        post.Title,
		Content:      post.Content,
		CoverImage:   post.CoverImage,
		Images:       post.Images,
		Status:       post.Status,
		ViewCount:    post.ViewCount + 1,
		LikeCount:    post.LikeCount,
		CommentCount: post.CommentCount,
		CreatedAt:    post.CreatedAt,
		UpdatedAt:    post.UpdatedAt,
		Author:       author,
		IsLiked:      isLiked,
	}

	return model.SuccessResponse(resp), nil
}

type UpdatePostLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewUpdatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePostLogic {
	return &UpdatePostLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *UpdatePostLogic) UpdatePost(postIDStr string, userIDStr string, userRole string, req *model.PostUpdateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的帖子ID"), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var post model.Post
	if err := l.svcCtx.DB.First(&post, postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
		}
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if post.UserID != userID && userRole != "admin" {
		return model.ErrorResponse(model.StatusForbidden, "无权编辑此帖子"), nil
	}

	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Images != nil {
		updates["images"] = req.Images
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if len(updates) == 0 {
		return model.ErrorResponse(model.StatusBadRequest, "没有需要更新的字段"), nil
	}

	if err := l.svcCtx.DB.Model(&post).Updates(updates).Error; err != nil {
		l.Logger.Errorf("更新帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "更新失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": "更新成功",
	}), nil
}

type DeletePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeletePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeletePostLogic {
	return &DeletePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeletePostLogic) DeletePost(postIDStr string, userIDStr string, userRole string) (*model.Response, error) {
	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的帖子ID"), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var post model.Post
	if err := l.svcCtx.DB.First(&post, postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
		}
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if post.UserID != userID && userRole != "admin" {
		return model.ErrorResponse(model.StatusForbidden, "无权删除此帖子"), nil
	}

	if err := l.svcCtx.DB.Model(&post).Update("status", "deleted").Error; err != nil {
		l.Logger.Errorf("删除帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "删除失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": "删除成功",
	}), nil
}

type GetPostListLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewGetPostListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostListLogic {
	return &GetPostListLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *GetPostListLogic) GetPostList(req *model.PageReq, userIDStr string, status string) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	offset := (req.Page - 1) * req.PageSize

	query := l.svcCtx.DB.Model(&model.Post{}).Preload("Author")

	if userIDStr != "" {
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err == nil {
			query = query.Where("user_id = ?", userID)
		}
	}

	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("status = ?", "published")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		l.Logger.Errorf("统计帖子数量失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	var posts []model.Post
	if err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&posts).Error; err != nil {
		l.Logger.Errorf("查询帖子列表失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	var postList []*model.PostListResp
	for _, post := range posts {
		author := &model.UserInfo{}
		if post.Author != nil {
			author.ID = post.Author.ID
			author.Username = post.Author.Username
			author.Nickname = post.Author.Nickname
			author.Avatar = post.Author.Avatar
			author.Role = post.Author.Role
		}

		postList = append(postList, &model.PostListResp{
			ID:           post.ID,
			UserID:       post.UserID,
			Title:        post.Title,
			CoverImage:   post.CoverImage,
			Status:       post.Status,
			ViewCount:    post.ViewCount,
			LikeCount:    post.LikeCount,
			CommentCount: post.CommentCount,
			CreatedAt:    post.CreatedAt,
			Author:       author,
		})
	}

	resp := &model.PageResp{
		List:     postList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	return model.SuccessResponse(resp), nil
}

type GetPostCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPostCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostCountLogic {
	return &GetPostCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPostCountLogic) GetPostCount(userIDStr string) (*model.Response, error) {
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var total int64
	l.svcCtx.DB.Model(&model.Post{}).Where("user_id = ? AND status != ?", userID, "deleted").Count(&total)

	var published int64
	l.svcCtx.DB.Model(&model.Post{}).Where("user_id = ? AND status = ?", userID, "published").Count(&published)

	var draft int64
	l.svcCtx.DB.Model(&model.Post{}).Where("user_id = ? AND status = ?", userID, "draft").Count(&draft)

	var archived int64
	l.svcCtx.DB.Model(&model.Post{}).Where("user_id = ? AND status = ?", userID, "archived").Count(&archived)

	resp := &model.PostCountResp{
		Total:     total,
		Published: published,
		Draft:     draft,
		Archived:  archived,
	}

	return model.SuccessResponse(resp), nil
}
