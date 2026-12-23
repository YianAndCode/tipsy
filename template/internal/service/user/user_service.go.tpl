package user

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"xorm.io/xorm"

	"{{ .ProjectName }}/internal/contract"
	"{{ .ProjectName }}/internal/contract/constant/errcode"
	"{{ .ProjectName }}/internal/contract/datatype"
	apperr "{{ .ProjectName }}/internal/contract/error"
	"{{ .ProjectName }}/internal/entity"
	"{{ .ProjectName }}/internal/repo/user"
)

type UserService struct {
	repo *user.UserRepo
	log  contract.Logger
}

func NewUserService(repo *user.UserRepo, logger contract.Logger) *UserService {
	return &UserService{
		repo: repo,
		log:  logger,
	}
}

// 注册
func (s *UserService) Register(ctx context.Context, in *RegisterInput) (*entity.User, error) {
	passwordHash, err := PasswordHash(in.Password)
	if err != nil {
		s.log.Errorf(ctx, "hash password failed: %s", err.Error())
		return nil, apperr.New(errcode.Other, apperr.WithErrMsg("hash password failed"), apperr.WithError(err))
	}

	// TODO: replace the timestamp placeholder with a real user ID generator.
	userId := datatype.UserId(time.Now().Unix())

	u, err := s.repo.Insert(ctx, userId, in.LoginName, passwordHash, in.Nickname)
	if err != nil {
		return nil, apperr.Db(err, "insert user failed")
	}

	return u, nil
}

// 登录
func (s *UserService) Login(ctx context.Context, in *LoginInput) (*entity.User, error) {
	if in.LoginName == "" {
		return nil, apperr.New(errcode.InvalidParam, apperr.WithMsg("invalid parameter"), apperr.WithErrMsg("login name is empty"))
	}

	u, err := s.repo.GetByLoginName(ctx, in.LoginName)
	if err != nil {
		if errors.Is(err, xorm.ErrNotExist) {
			return nil, apperr.New(
				errcode.InvalidCredential,
				apperr.WithMsg("invalid login name or password"),
				apperr.WithErrMsg("user not found"),
			)
		}
		return nil, apperr.Db(err, "get user by login name failed")
	}

	if !PasswordVerify(in.Password, u.Password) {
		return nil, apperr.New(
			errcode.InvalidCredential,
			apperr.WithMsg("invalid login name or password"),
			apperr.WithErrMsg("password not match"),
		)
	}

	return u, nil
}

// 加密密码
func PasswordHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// 密码校验
func PasswordVerify(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
