package criteriaschema

import (
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/models/criteriavalueschema"
)

type CriteriaSchema struct {
	Operand         enum.Operand                             `json:"operand"`
	AllowedOperator []enum.AllowedOperator                   `json:"allowed_operator"`
	ValueSchema     *criteriavalueschema.CriteriaValueSchema `json:"value_schema"`
	Object          string                                   `json:"object"`
}
