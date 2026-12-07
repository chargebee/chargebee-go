package creditrate

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/creditrate"
	"net/url"
)

func CreateCreditRate(id string, params *creditrate.CreateCreditRateRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/create_credit_rate", url.PathEscape(id)), params).SetIdempotency(true)
}
func UpdateCreditRate(id string, params *creditrate.UpdateCreditRateRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/update_credit_rate", url.PathEscape(id)), params).SetIdempotency(true)
}
func RetrieveCreditRate(id string) chargebee.Request {
	return chargebee.Send("GET", fmt.Sprintf("/metered_features/%v/credit_rate", url.PathEscape(id)), nil)
}
func SetCreditRateOverride(id string, params *creditrate.SetCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/set_credit_rate_override", url.PathEscape(id)), params).SetIdempotency(true)
}
func RetrieveCreditRateOverride(id string, params *creditrate.RetrieveCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("GET", fmt.Sprintf("/metered_features/%v/credit_rate_override", url.PathEscape(id)), params)
}
func RemoveCreditRateOverride(id string, params *creditrate.RemoveCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/remove_credit_rate_override", url.PathEscape(id)), params).SetIdempotency(true)
}
func ListCreditRateVersionsForMeteredFeature(id string, params *creditrate.ListCreditRateVersionsForMeteredFeatureRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/metered_features/%v/credit_rate_versions", url.PathEscape(id)), params)
}
