package preference

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/preference"
)

func List(params *preference.ListRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/preferences"), params)
}
func Upsert(params *preference.UpsertRequestParams) chargebee.Request {
	return chargebee.Send("POST", fmt.Sprintf("/preferences"), params).SetIdempotency(true)
}
