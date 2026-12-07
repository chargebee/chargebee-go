package applicability

import (
	applicabilityEnum "github.com/chargebee/chargebee-go/v3/models/applicability/enum"
)

type Applicability struct {
	Preference string                     `json:"preference"`
	Operator   applicabilityEnum.Operator `json:"operator"`
	Values     []string                   `json:"values"`
	Object     string                     `json:"object"`
}
