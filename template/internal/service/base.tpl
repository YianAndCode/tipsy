package {{ .ServiceName | ToSnakeCase }}

import "{{ .ProjectName }}/internal/contract"

type {{ .ServiceName }}Service struct {
	log contract.Logger
}

func New{{ .ServiceName }}Service(logger contract.Logger) *{{ .ServiceName }}Service {
	return &{{ .ServiceName }}Service{
		log: logger,
	}
}
