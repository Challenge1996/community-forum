package user

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"context"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type GetUserInfoLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *GetUserInfoLogic) GetUserInfo(userIDStr string) (*model.Response, error) {
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var user model.User
	if err := l.svcCtx.DB.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "用户不存在"), nil
		}
		l.Logger.Errorf("查询用户失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if user.Status != "active" {
		return model.ErrorResponse(model.StatusForbidden, "用户已被禁用"), nil
	}

	var postCount int64
	l.svcCtx.DB.Model(&model.Post{}).Where("user_id = ? AND status = ?", userID, "published").Count(&postCount)

	var commentCount int64
	l.svcCtx.DB.Model(&model.Comment{}).Where("user_id = ? AND status = ?", userID, "active").Count(&commentCount)

	resp := &model.UserProfileResp{
		ID:           user.ID,
		Username:     user.Username,
		Nickname:     user.Nickname,
		Avatar:       user.Avatar,
		Bio:          user.Bio,
		Role:         user.Role,
		CreatedAt:    user.CreatedAt,
		PostCount:    postCount,
		CommentCount: commentCount,
	}

	return model.SuccessResponse(resp), nil
}

type UpdateUserInfoLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewUpdateUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserInfoLogic {
	return &UpdateUserInfoLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *UpdateUserInfoLogic) UpdateUserInfo(userIDStr string, req *model.UserUpdateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var user model.User
	if err := l.svcCtx.DB.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "用户不存在"), nil
		}
		l.Logger.Errorf("查询用户失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	updates := make(map[string]interface{})
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}

	if len(updates) == 0 {
		return model.ErrorResponse(model.StatusBadRequest, "没有需要更新的字段"), nil
	}

	if err := l.svcCtx.DB.Model(&user).Updates(updates).Error; err != nil {
		l.Logger.Errorf("更新用户信息失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "更新失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": "更新成功",
	}), nil
}

type GetCurrentUserLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
}

func NewGetCurrentUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCurrentUserLogic {
	return &GetCurrentUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCurrentUserLogic) GetCurrentUser(userIDStr string) (*model.Response, error) {
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的用户ID"), nil
	}

	var user model.User
	if err := l.svcCtx.DB.First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "用户不存在"), nil
		}
		l.Logger.Errorf("查询用户失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	resp := &model.UserInfoResp{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Bio:       user.Bio,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}

	return model.SuccessResponse(resp), nil
}
