package citation

import (
	citationEnum "github.com/chargebee/chargebee-go/v3/models/citation/enum"
)

type Citation struct {
	Id              string                       `json:"id"`
	ParamName       string                       `json:"param_name"`
	Content         string                       `json:"content"`
	ConfidenceLevel citationEnum.ConfidenceLevel `json:"confidence_level"`
	AuthorName      string                       `json:"author_name"`
	CreatedAt       int64                        `json:"created_at"`
	Object          string                       `json:"object"`
}
