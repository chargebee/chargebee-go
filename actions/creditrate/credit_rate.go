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
func CancelScheduledCreditRateChange(id string, params *creditrate.CancelScheduledCreditRateChangeRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/cancel_scheduled_credit_rate_change", url.PathEscape(id)), params).SetIdempotency(true)
}
func ListCreditRateVersionsForMeteredFeature(id string, params *creditrate.ListCreditRateVersionsForMeteredFeatureRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/metered_features/%v/credit_rate_versions", url.PathEscape(id)), params)
}
