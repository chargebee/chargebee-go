package meterconfiguration

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/meterconfiguration"
	"net/url"
)

func MeterConfigurationsForMeteredFeature(id string, params *meterconfiguration.MeterConfigurationsForMeteredFeatureRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/metered_features/%v/meter_configurations", url.PathEscape(id)), params)
}
func UpsertMeterConfigurations(id string, params *meterconfiguration.UpsertMeterConfigurationsRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/meter_configurations", url.PathEscape(id)), params).SetIdempotency(true)
}
func RemoveMeterConfigurations(id string, params *meterconfiguration.RemoveMeterConfigurationsRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/meter_configurations/remove", url.PathEscape(id)), params).SetIdempotency(true)
}
