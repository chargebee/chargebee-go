package creditrateoverride

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/creditrateoverride"
	"net/url"
)

func SetCreditRateOverride(id string, params *creditrateoverride.SetCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/set_credit_rate_override", url.PathEscape(id)), params).SetIdempotency(true)
}
func RetrieveCreditRateOverride(id string, params *creditrateoverride.RetrieveCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("GET", fmt.Sprintf("/metered_features/%v/credit_rate_override", url.PathEscape(id)), params)
}
func RemoveCreditRateOverride(id string, params *creditrateoverride.RemoveCreditRateOverrideRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/remove_credit_rate_override", url.PathEscape(id)), params).SetIdempotency(true)
}
func CancelScheduledCreditRateOverrideChange(id string, params *creditrateoverride.CancelScheduledCreditRateOverrideChangeRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/metered_features/%v/cancel_scheduled_credit_rate_override_change", url.PathEscape(id)), params).SetIdempotency(true)
}
