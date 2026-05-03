package comment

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

type CreateCommentLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *CreateCommentLogic) CreateComment(userIDStr string, req *model.CommentCreateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var post model.Post
	if err := l.svcCtx.DB.First(&post, req.PostID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
		}
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if post.Status != "published" {
		return model.ErrorResponse(model.StatusForbidden, "无法评论此帖子"), nil
	}

	if req.ParentID > 0 {
		var parentComment model.Comment
		if err := l.svcCtx.DB.First(&parentComment, req.ParentID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "回复的评论不存在"), nil
			}
			l.Logger.Errorf("查询父评论失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
		if parentComment.PostID != req.PostID {
			return model.ErrorResponse(model.StatusBadRequest, "评论与帖子不匹配"), nil
		}
	}

	comment := &model.Comment{
		PostID:        req.PostID,
		UserID:        userID,
		ParentID:      req.ParentID,
		ReplyToUserID: req.ReplyToUserID,
		Content:       req.Content,
		Status:        "active",
	}

	if err := l.svcCtx.DB.Create(comment).Error; err != nil {
		l.Logger.Errorf("创建评论失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "评论失败"), err
	}

	now := time.Now()
	l.svcCtx.DB.Model(&post).Updates(map[string]interface{}{
		"comment_count":     gorm.Expr("comment_count + ?", 1),
		"last_commented_at": now,
	})

	return model.SuccessResponse(map[string]interface{}{
		"comment_id": comment.ID,
		"message":    "评论成功",
	}), nil
}

type DeleteCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCommentLogic {
	return &DeleteCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCommentLogic) DeleteComment(commentIDStr string, userIDStr string, userRole string) (*model.Response, error) {
	commentID, err := strconv.ParseInt(commentIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的评论ID"), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var comment model.Comment
	if err := l.svcCtx.DB.First(&comment, commentID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "评论不存在"), nil
		}
		l.Logger.Errorf("查询评论失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	var post model.Post
	if err := l.svcCtx.DB.First(&post, comment.PostID).Error; err != nil {
		l.Logger.Errorf("查询帖子失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	canDelete := false
	if comment.UserID == userID {
		canDelete = true
	}
	if post.UserID == userID {
		canDelete = true
	}
	if userRole == "admin" {
		canDelete = true
	}

	if !canDelete {
		return model.ErrorResponse(model.StatusForbidden, "无权删除此评论"), nil
	}

	if err := l.svcCtx.DB.Model(&comment).Update("status", "deleted").Error; err != nil {
		l.Logger.Errorf("删除评论失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "删除失败"), err
	}

	l.svcCtx.DB.Model(&post).Update("comment_count", gorm.Expr("GREATEST(comment_count - ?, 0)", 1))

	return model.SuccessResponse(map[string]interface{}{
		"message": "删除成功",
	}), nil
}

type GetCommentListLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewGetCommentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCommentListLogic {
	return &GetCommentListLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *GetCommentListLogic) GetCommentList(postIDStr string, req *model.PageReq, currentUserIDStr string) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的帖子ID"), nil
	}

	var currentUserID int64
	if currentUserIDStr != "" {
		currentUserID, _ = strconv.ParseInt(currentUserIDStr, 10, 64)
	}

	offset := (req.Page - 1) * req.PageSize

	query := l.svcCtx.DB.Model(&model.Comment{}).
		Where("post_id = ? AND parent_id = 0 AND status = ?", postID, "active")

	var total int64
	if err := query.Count(&total).Error; err != nil {
		l.Logger.Errorf("统计评论数量失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	var comments []model.Comment
	if err := query.Preload("Author").Preload("ReplyToUser").
		Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&comments).Error; err != nil {
		l.Logger.Errorf("查询评论列表失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	var commentList []*model.CommentDetailResp
	for _, comment := range comments {
		author := &model.UserInfo{}
		if comment.Author != nil {
			author.ID = comment.Author.ID
			author.Username = comment.Author.Username
			author.Nickname = comment.Author.Nickname
			author.Avatar = comment.Author.Avatar
			author.Role = comment.Author.Role
		}

		var replyToUser *model.UserInfo
		if comment.ReplyToUser != nil && comment.ReplyToUserID > 0 {
			replyToUser = &model.UserInfo{
				ID:       comment.ReplyToUser.ID,
				Username: comment.ReplyToUser.Username,
				Nickname: comment.ReplyToUser.Nickname,
				Avatar:   comment.ReplyToUser.Avatar,
				Role:     comment.ReplyToUser.Role,
			}
		}

		isLiked := false
		if currentUserID > 0 {
			var count int64
			l.svcCtx.DB.Model(&model.Like{}).Where("user_id = ? AND target_type = ? AND target_id = ?", currentUserID, "comment", comment.ID).Count(&count)
			isLiked = count > 0
		}

		var replies []*model.CommentReply
		var replyComments []model.Comment
		l.svcCtx.DB.Where("parent_id = ? AND status = ?", comment.ID, "active").
			Preload("Author").Preload("ReplyToUser").
			Order("created_at ASC").Limit(5).Find(&replyComments)

		for _, reply := range replyComments {
			replyAuthor := &model.UserInfo{}
			if reply.Author != nil {
				replyAuthor.ID = reply.Author.ID
				replyAuthor.Username = reply.Author.Username
				replyAuthor.Nickname = reply.Author.Nickname
				replyAuthor.Avatar = reply.Author.Avatar
				replyAuthor.Role = reply.Author.Role
			}

			var replyToUser2 *model.UserInfo
			if reply.ReplyToUser != nil && reply.ReplyToUserID > 0 {
				replyToUser2 = &model.UserInfo{
					ID:       reply.ReplyToUser.ID,
					Username: reply.ReplyToUser.Username,
					Nickname: reply.ReplyToUser.Nickname,
					Avatar:   reply.ReplyToUser.Avatar,
					Role:     reply.ReplyToUser.Role,
				}
			}

			replyIsLiked := false
			if currentUserID > 0 {
				var count int64
				l.svcCtx.DB.Model(&model.Like{}).Where("user_id = ? AND target_type = ? AND target_id = ?", currentUserID, "comment", reply.ID).Count(&count)
				replyIsLiked = count > 0
			}

			replies = append(replies, &model.CommentReply{
				ID:            reply.ID,
				PostID:        reply.PostID,
				UserID:        reply.UserID,
				ParentID:      reply.ParentID,
				ReplyToUserID: reply.ReplyToUserID,
				Content:       reply.Content,
				Status:        reply.Status,
				LikeCount:     reply.LikeCount,
				CreatedAt:     reply.CreatedAt,
				Author:        replyAuthor,
				ReplyToUser:   replyToUser2,
				IsLiked:       replyIsLiked,
			})
		}

		commentList = append(commentList, &model.CommentDetailResp{
			ID:            comment.ID,
			PostID:        comment.PostID,
			UserID:        comment.UserID,
			ParentID:      comment.ParentID,
			ReplyToUserID: comment.ReplyToUserID,
			Content:       comment.Content,
			Status:        comment.Status,
			LikeCount:     comment.LikeCount,
			CreatedAt:     comment.CreatedAt,
			UpdatedAt:     comment.UpdatedAt,
			Author:        author,
			ReplyToUser:   replyToUser,
			Replies:       replies,
			IsLiked:       isLiked,
		})
	}

	resp := &model.CommentListResp{
		Comments: commentList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	return model.SuccessResponse(resp), nil
}
