package subscriptioncreditrate

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/subscriptioncreditrate"
	"net/url"
)

func ListSubscriptionCreditRatesForSubscription(id string, params *subscriptioncreditrate.ListSubscriptionCreditRatesForSubscriptionRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/subscriptions/%v/credit_rates", url.PathEscape(id)), params)
}
