// {{ .HandlerName }}
func (c *{{ .ControllerName }}Controller) {{ .HandlerName }}(ctx *gin.Context) (any, error) {
	return c.{{ .PrivateHandlerName }}(ctx)
}

func (c *{{ .ControllerName }}Controller) {{ .PrivateHandlerName }}(ctx *gin.Context) (*dto.{{ .ResponseName }}, error) {
	var req dto.{{ .RequestName }}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(errcode.InvalidParam, apperr.WithMsg("invalid parameter"), apperr.WithErrMsg(err.Error()))
	}

	// TODO

	return &dto.{{ .ResponseName }}{}, nil
}
