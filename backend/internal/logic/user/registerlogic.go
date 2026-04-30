package user

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/utils"
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	validate *validator.Validate
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *RegisterLogic) Register(req *model.UserRegisterReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	var existingUser model.User
	if err := l.svcCtx.DB.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			l.Logger.Errorf("查询用户失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
	} else {
		if existingUser.Username == req.Username {
			return model.ErrorResponse(model.StatusBadRequest, "用户名已存在"), nil
		}
		return model.ErrorResponse(model.StatusBadRequest, "邮箱已被注册"), nil
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		l.Logger.Errorf("密码加密失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Nickname:     req.Nickname,
		Role:         "user",
		Status:       "active",
	}

	if user.Nickname == "" {
		user.Nickname = user.Username
	}

	if err := l.svcCtx.DB.Create(user).Error; err != nil {
		l.Logger.Errorf("创建用户失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "注册失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
		"message":  "注册成功",
	}), nil
}

var (
	ErrUserExists     = errors.New("用户已存在")
	ErrCreateFailed   = errors.New("创建用户失败")
)
