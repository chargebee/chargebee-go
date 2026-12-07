package invoiceretrycontext

import (
	"fmt"
	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/models/invoiceretrycontext"
)

func List(params *invoiceretrycontext.ListRequestParams) chargebee.ListRequest {
	return chargebee.SendList("GET", fmt.Sprintf("/invoice_retry_contexts"), params)
}
