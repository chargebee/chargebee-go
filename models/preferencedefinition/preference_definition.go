package preferencedefinition

import (
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/filter"
	"github.com/chargebee/chargebee-go/v3/models/applicability"
	"github.com/chargebee/chargebee-go/v3/models/criteriaschema"
	preferenceDefinitionEnum "github.com/chargebee/chargebee-go/v3/models/preferencedefinition/enum"
	"github.com/chargebee/chargebee-go/v3/models/valueschema"
)

type PreferenceDefinition struct {
	Id              string               `json:"id"`
	PreferenceGroup enum.PreferenceGroup `json:"preference_group"`
	MainGroup       string               `json:"main_group"`
	SubGroup        string               `json:"sub_group"`
	Description     string               `json:"description"`
	//Deprecated: this field is deprecated
	DocLink                string                                         `json:"doc_link"`
	AccessMode             enum.AccessMode                                `json:"access_mode"`
	OverridableInInterface bool                                           `json:"overridable_in_interface"`
	OverridableInApi       bool                                           `json:"overridable_in_api"`
	ApplicabilityOperator  preferenceDefinitionEnum.ApplicabilityOperator `json:"applicability_operator"`
	//Deprecated: this field is deprecated
	IsNamespace bool `json:"is_namespace"`
	//Deprecated: this field is deprecated
	KeyInternalName string                           `json:"key_internal_name"`
	Applicability   []*applicability.Applicability   `json:"applicability"`
	ValueSchema     *valueschema.ValueSchema         `json:"value_schema"`
	CriteriaSchema  []*criteriaschema.CriteriaSchema `json:"criteria_schema"`
	Object          string                           `json:"object"`
}
type ListDefinitionsRequestParams struct {
	PreferenceGroup *filter.EnumFilter `json:"preference_group"`
}
