package meterconfiguration

import (
	"encoding/json"
	meterConfigurationEnum "github.com/chargebee/chargebee-go/v3/models/meterconfiguration/enum"
)

type MeterConfiguration struct {
	Name      meterConfigurationEnum.Name `json:"name"`
	CreatedAt int64                       `json:"created_at"`
	UpdatedAt int64                       `json:"updated_at"`
	Value     json.RawMessage             `json:"value"`
	Object    string                      `json:"object"`
}
type MeterConfigurationsForMeteredFeatureRequestParams struct {
	Limit  *int32 `json:"limit,omitempty"`
	Offset string `json:"offset,omitempty"`
}
type UpsertMeterConfigurationsRequestParams struct {
	MeterConfigurations []*UpsertMeterConfigurationsMeterConfigurationParams `json:"meter_configurations,omitempty"`
}
type UpsertMeterConfigurationsMeterConfigurationParams struct {
	Name  meterConfigurationEnum.Name `json:"name"`
	Value map[string]interface{}      `json:"value"`
}
type RemoveMeterConfigurationsRequestParams struct {
	MeterConfigurations []*RemoveMeterConfigurationsMeterConfigurationParams `json:"meter_configurations,omitempty"`
}
type RemoveMeterConfigurationsMeterConfigurationParams struct {
	Name meterConfigurationEnum.Name `json:"name"`
}
