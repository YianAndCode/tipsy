package {{ .ControllerName | ToSnakeCase }}

import (
	"github.com/gin-gonic/gin"

	"{{ .ProjectName }}/internal/contract/constant/errcode"
	apperr "{{ .ProjectName }}/internal/contract/error"
	"{{ .ProjectName }}/internal/controller/dto"
)

type {{ .ControllerName }}Controller struct {
}

func New{{ .ControllerName }}Controller() *{{ .ControllerName }}Controller {
	return &{{ .ControllerName }}Controller{}
}

// SomeMethod
func (c *{{ .ControllerName }}Controller) SomeMethod(ctx *gin.Context) (any, error) {
	return c.someMethod(ctx)
}

func (c *{{ .ControllerName }}Controller) someMethod(ctx *gin.Context) (*dto.{{ .ControllerName }}SomeMethodResponse, error) {
	var req dto.{{ .ControllerName }}SomeMethodRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(errcode.InvalidParam, apperr.WithMsg("invalid parameter"), apperr.WithErrMsg(err.Error()))
	}

	// TODO

	return &dto.{{ .ControllerName }}SomeMethodResponse{}, nil
}
