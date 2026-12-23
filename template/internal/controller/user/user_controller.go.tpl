package user

import (
	"github.com/gin-gonic/gin"

	"{{ .ProjectName }}/internal/contract/constant/errcode"
	apperr "{{ .ProjectName }}/internal/contract/error"
	"{{ .ProjectName }}/internal/controller/dto"
	"{{ .ProjectName }}/internal/service/user"
)

type UserController struct {
	service *user.UserService
}

func NewUserController(
	service *user.UserService,
) *UserController {
	return &UserController{
		service: service,
	}
}

// 登录
func (c *UserController) Login(ctx *gin.Context) (any, error) {
	return c.login(ctx)
}

func (c *UserController) login(ctx *gin.Context) (*dto.UserLoginResponse, error) {
	var req dto.UserLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(errcode.InvalidParam, apperr.WithMsg("invalid parameter"), apperr.WithErrMsg(err.Error()))
	}

	u, err := c.service.Login(ctx, &user.LoginInput{
		LoginName: req.LoginName,
		Password:  req.Password,
	})
	if err != nil {
		return nil, err
	}

	return &dto.UserLoginResponse{
		Nickname: u.Nickname,
	}, nil
}

// 注册
func (c *UserController) Register(ctx *gin.Context) (any, error) {
	return c.register(ctx)
}

func (c *UserController) register(ctx *gin.Context) (*dto.UserRegisterResponse, error) {
	var req dto.UserRegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(errcode.InvalidParam, apperr.WithMsg("invalid parameter"), apperr.WithErrMsg(err.Error()))
	}

	u, err := c.service.Register(ctx, &user.RegisterInput{
		LoginName: req.LoginName,
		Password:  req.Password,
		Nickname:  req.Nickname,
	})
	if err != nil {
		return nil, err
	}

	return &dto.UserRegisterResponse{
		Nickname: u.Nickname,
	}, nil
}
