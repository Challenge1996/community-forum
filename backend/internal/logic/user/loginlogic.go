package user

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/utils"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type LoginLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *LoginLogic) Login(req *model.UserLoginReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	var user model.User
	if err := l.svcCtx.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusBadRequest, "用户名或密码错误"), nil
		}
		l.Logger.Errorf("查询用户失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if user.Status != "active" {
		return model.ErrorResponse(model.StatusForbidden, "账号已被禁用"), nil
	}

	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return model.ErrorResponse(model.StatusBadRequest, "用户名或密码错误"), nil
	}

	token, err := utils.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
		l.svcCtx.Config.Jwt.AccessSecret,
		l.svcCtx.Config.Jwt.AccessExpire,
	)
	if err != nil {
		l.Logger.Errorf("生成token失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "登录失败"), err
	}

	expireTime := time.Now().Unix() + l.svcCtx.Config.Jwt.AccessExpire

	resp := &model.UserLoginResp{
		UserID:      user.ID,
		Username:    user.Username,
		Nickname:    user.Nickname,
		Avatar:      user.Avatar,
		Role:        user.Role,
		AccessToken: token,
		ExpireTime:  expireTime,
	}

	return model.SuccessResponse(resp), nil
}
