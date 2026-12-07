package preference

import (
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/filter"
	preferenceEnum "github.com/chargebee/chargebee-go/v3/models/preference/enum"
)

type Preference struct {
	Id                       string               `json:"id"`
	PreferenceGroup          enum.PreferenceGroup `json:"preference_group"`
	Value                    string               `json:"value"`
	Level                    int32                `json:"level"`
	Criteria                 []*Criteria          `json:"criteria"`
	AllowOverrideInInterface bool                 `json:"allow_override_in_interface"`
	AllowOverrideInApi       bool                 `json:"allow_override_in_api"`
	ModifiedAt               int64                `json:"modified_at"`
	Object                   string               `json:"object"`
}
type Criteria struct {
	Operand  enum.Operand                    `json:"operand"`
	Operator preferenceEnum.CriteriaOperator `json:"operator"`
	Values   []string                        `json:"values"`
	Object   string                          `json:"object"`
}
type ListRequestParams struct {
	PreferenceGroup *filter.EnumFilter `json:"preference_group"`
}
type UpsertRequestParams struct {
	Preferences []*UpsertPreferenceParams `json:"preferences,omitempty"`
}
type UpsertPreferenceParams struct {
	Id                       string        `json:"id"`
	Value                    string        `json:"value"`
	AllowOverrideInInterface *bool         `json:"allow_override_in_interface,omitempty"`
	Level                    *int32        `json:"level,omitempty"`
	Criteria                 []interface{} `json:"criteria,omitempty"`
}
