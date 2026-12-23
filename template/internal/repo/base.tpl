package {{ .RepoName | ToSnakeCase }}

import (
	"xorm.io/xorm"

	"{{ .ProjectName }}/internal/data"
)

type {{ .RepoName }}Repo struct {
	data.Base
}

func New{{ .RepoName }}Repo(db *xorm.Engine) *{{ .RepoName }}Repo {
	return &{{ .RepoName }}Repo{
		Base: data.NewBase(db),
	}
}
