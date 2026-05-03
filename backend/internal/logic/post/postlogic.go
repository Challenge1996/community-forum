package post

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"context"
	"strconv"
	"time"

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

	if req.CategoryID > 0 {
		var category model.Category
		if err := l.svcCtx.DB.Where("id = ? AND status = ?", req.CategoryID, "active").First(&category).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "分类不存在或已禁用"), nil
			}
			l.Logger.Errorf("查询分类失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
	}

	status := req.Status
	if status == "" {
		status = "published"
	}

	now := time.Now()
	post := &model.Post{
		UserID:          userID,
		CategoryID:      req.CategoryID,
		Title:           req.Title,
		Content:         req.Content,
		CoverImage:      req.CoverImage,
		Images:          model.StringArray(req.Images),
		Status:          status,
		LastCommentedAt: &now,
	}

	if err := l.svcCtx.DB.Create(post).Error; err != nil {
		l.Logger.Errorf("创建帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "创建帖子失败"), err
	}

	if req.CategoryID > 0 {
		l.svcCtx.DB.Model(&model.Category{}).Where("id = ?", req.CategoryID).Update("post_count", gorm.Expr("post_count + ?", 1))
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
	if err := l.svcCtx.DB.Preload("Author").Preload("Category").First(&post, postID).Error; err != nil {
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

	category := &model.CategoryInfo{}
	if post.Category != nil {
		category.ID = post.Category.ID
		category.ParentID = post.Category.ParentID
		category.Name = post.Category.Name
		category.Slug = post.Category.Slug
		category.Icon = post.Category.Icon
	}

	resp := &model.PostDetailResp{
		ID:              post.ID,
		UserID:          post.UserID,
		CategoryID:      post.CategoryID,
		Title:           post.Title,
		Content:         post.Content,
		CoverImage:      post.CoverImage,
		Images:          post.Images,
		Status:          post.Status,
		ViewCount:       post.ViewCount + 1,
		LikeCount:       post.LikeCount,
		CommentCount:    post.CommentCount,
		IsTop:           post.IsTop,
		LastCommentedAt: post.LastCommentedAt,
		CreatedAt:       post.CreatedAt,
		UpdatedAt:       post.UpdatedAt,
		Author:          author,
		Category:        category,
		IsLiked:         isLiked,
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

	oldCategoryID := post.CategoryID

	if req.CategoryID > 0 && req.CategoryID != oldCategoryID {
		var category model.Category
		if err := l.svcCtx.DB.Where("id = ? AND status = ?", req.CategoryID, "active").First(&category).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "分类不存在或已禁用"), nil
			}
			l.Logger.Errorf("查询分类失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
	}

	updates := make(map[string]interface{})
	if req.CategoryID > 0 {
		updates["category_id"] = req.CategoryID
	}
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
		updates["images"] = model.StringArray(req.Images)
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

	if req.CategoryID > 0 && req.CategoryID != oldCategoryID {
		if oldCategoryID > 0 {
			l.svcCtx.DB.Model(&model.Category{}).Where("id = ?", oldCategoryID).Update("post_count", gorm.Expr("post_count - ?", 1))
		}
		l.svcCtx.DB.Model(&model.Category{}).Where("id = ?", req.CategoryID).Update("post_count", gorm.Expr("post_count + ?", 1))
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

	categoryID := post.CategoryID

	if err := l.svcCtx.DB.Model(&post).Update("status", "deleted").Error; err != nil {
		l.Logger.Errorf("删除帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "删除失败"), err
	}

	if categoryID > 0 {
		l.svcCtx.DB.Model(&model.Category{}).Where("id = ?", categoryID).Update("post_count", gorm.Expr("post_count - ?", 1))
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

func (l *GetPostListLogic) GetPostList(req *model.PageReq, userIDStr string, status string, categoryIDStr string, sortBy string) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	offset := (req.Page - 1) * req.PageSize

	query := l.svcCtx.DB.Model(&model.Post{}).Preload("Author").Preload("Category")

	if userIDStr != "" {
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err == nil {
			query = query.Where("user_id = ?", userID)
		}
	}

	if categoryIDStr != "" {
		categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
		if err == nil {
			var childIDs []int64
			childIDs = append(childIDs, categoryID)
			l.getChildCategoryIDs(categoryID, &childIDs)
			query = query.Where("category_id IN ?", childIDs)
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

	switch sortBy {
	case "last_comment":
		query = query.Order("is_top DESC, last_commented_at DESC")
	case "created":
		query = query.Order("is_top DESC, created_at DESC")
	case "oldest":
		query = query.Order("is_top DESC, created_at ASC")
	default:
		query = query.Order("is_top DESC, last_commented_at DESC, created_at DESC")
	}

	var posts []model.Post
	if err := query.Offset(offset).Limit(req.PageSize).Find(&posts).Error; err != nil {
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

		category := &model.CategoryInfo{}
		if post.Category != nil {
			category.ID = post.Category.ID
			category.ParentID = post.Category.ParentID
			category.Name = post.Category.Name
			category.Slug = post.Category.Slug
			category.Icon = post.Category.Icon
		}

		postList = append(postList, &model.PostListResp{
			ID:              post.ID,
			UserID:          post.UserID,
			CategoryID:      post.CategoryID,
			Title:           post.Title,
			CoverImage:      post.CoverImage,
			Status:          post.Status,
			ViewCount:       post.ViewCount,
			LikeCount:       post.LikeCount,
			CommentCount:    post.CommentCount,
			IsTop:           post.IsTop,
			LastCommentedAt: post.LastCommentedAt,
			CreatedAt:       post.CreatedAt,
			Author:          author,
			Category:        category,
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

func (l *GetPostListLogic) getChildCategoryIDs(parentID int64, childIDs *[]int64) {
	var children []model.Category
	if err := l.svcCtx.DB.Where("parent_id = ? AND status = ?", parentID, "active").Find(&children).Error; err != nil {
		return
	}
	for _, child := range children {
		*childIDs = append(*childIDs, child.ID)
		l.getChildCategoryIDs(child.ID, childIDs)
	}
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

type TogglePostTopLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewTogglePostTopLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TogglePostTopLogic {
	return &TogglePostTopLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *TogglePostTopLogic) TogglePostTop(req *model.PostTopReq, userRole string) (*model.Response, error) {
	if userRole != "admin" {
		return model.ErrorResponse(model.StatusForbidden, "只有管理员可以置顶帖子"), nil
	}

	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	var post model.Post
	if err := l.svcCtx.DB.First(&post, req.PostID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
		}
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if err := l.svcCtx.DB.Model(&post).Update("is_top", req.IsTop).Error; err != nil {
		l.Logger.Errorf("更新置顶状态失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "操作失败"), err
	}

	message := "置顶成功"
	if !req.IsTop {
		message = "取消置顶成功"
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": message,
		"is_top":  req.IsTop,
	}), nil
}
