package like

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"context"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ToggleLikeLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewToggleLikeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ToggleLikeLogic {
	return &ToggleLikeLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *ToggleLikeLogic) ToggleLike(userIDStr string, req *model.LikeReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	if req.TargetType == "post" {
		var post model.Post
		if err := l.svcCtx.DB.First(&post, req.TargetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "帖子不存在"), nil
			}
			l.Logger.Errorf("查询帖子失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
		if post.Status != "published" {
			return model.ErrorResponse(model.StatusForbidden, "无法点赞此帖子"), nil
		}
	} else if req.TargetType == "comment" {
		var comment model.Comment
		if err := l.svcCtx.DB.First(&comment, req.TargetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "评论不存在"), nil
			}
			l.Logger.Errorf("查询评论失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
		if comment.Status != "active" {
			return model.ErrorResponse(model.StatusForbidden, "无法点赞此评论"), nil
		}
	}

	var existingLike model.Like
	if err := l.svcCtx.DB.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, req.TargetType, req.TargetID).First(&existingLike).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			l.Logger.Errorf("查询点赞记录失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}

		like := &model.Like{
			UserID:     userID,
			TargetType: req.TargetType,
			TargetID:   req.TargetID,
		}

		if err := l.svcCtx.DB.Create(like).Error; err != nil {
			l.Logger.Errorf("创建点赞记录失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "点赞失败"), err
		}

		if req.TargetType == "post" {
			l.svcCtx.DB.Model(&model.Post{}).Where("id = ?", req.TargetID).Update("like_count", gorm.Expr("like_count + ?", 1))
		} else {
			l.svcCtx.DB.Model(&model.Comment{}).Where("id = ?", req.TargetID).Update("like_count", gorm.Expr("like_count + ?", 1))
		}

		var likeCount int
		if req.TargetType == "post" {
			var post model.Post
			l.svcCtx.DB.Select("like_count").First(&post, req.TargetID)
			likeCount = post.LikeCount
		} else {
			var comment model.Comment
			l.svcCtx.DB.Select("like_count").First(&comment, req.TargetID)
			likeCount = comment.LikeCount
		}

		return model.SuccessResponse(&model.LikeResp{
			IsLiked:   true,
			LikeCount: likeCount,
		}), nil
	} else {
		if err := l.svcCtx.DB.Delete(&existingLike).Error; err != nil {
			l.Logger.Errorf("取消点赞失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "取消点赞失败"), err
		}

		if req.TargetType == "post" {
			l.svcCtx.DB.Model(&model.Post{}).Where("id = ?", req.TargetID).Update("like_count", gorm.Expr("GREATEST(like_count - ?, 0)", 1))
		} else {
			l.svcCtx.DB.Model(&model.Comment{}).Where("id = ?", req.TargetID).Update("like_count", gorm.Expr("GREATEST(like_count - ?, 0)", 1))
		}

		var likeCount int
		if req.TargetType == "post" {
			var post model.Post
			l.svcCtx.DB.Select("like_count").First(&post, req.TargetID)
			likeCount = post.LikeCount
		} else {
			var comment model.Comment
			l.svcCtx.DB.Select("like_count").First(&comment, req.TargetID)
			likeCount = comment.LikeCount
		}

		return model.SuccessResponse(&model.LikeResp{
			IsLiked:   false,
			LikeCount: likeCount,
		}), nil
	}
}
