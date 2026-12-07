package invoiceretrycontext

import (
	"encoding/json"
	"github.com/chargebee/chargebee-go/v3/filter"
)

type InvoiceRetryContext struct {
	InvoiceId        string          `json:"invoice_id"`
	RetrySegmentId   string          `json:"retry_segment_id"`
	RetrySegmentName string          `json:"retry_segment_name"`
	RetrySettings    json.RawMessage `json:"retry_settings"`
	Object           string          `json:"object"`
}
type ListRequestParams struct {
	Limit          *int32               `json:"limit,omitempty"`
	Offset         string               `json:"offset,omitempty"`
	Invoice        *ListInvoiceParams   `json:"invoice,omitempty"`
	InvoiceId      *filter.StringFilter `json:"invoice_id,omitempty"`
	RetrySegmentId *filter.StringFilter `json:"retry_segment_id,omitempty"`
}
type ListInvoiceParams struct {
	DunningStatus *filter.EnumFilter `json:"dunning_status,omitempty"`
}
