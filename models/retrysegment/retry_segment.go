package retrysegment

import (
	"encoding/json"
	"github.com/chargebee/chargebee-go/v3/enum"
)

type RetrySegment struct {
	Id            string          `json:"id"`
	Name          string          `json:"name"`
	RetryType     enum.RetryType  `json:"retry_type"`
	Enabled       bool            `json:"enabled"`
	Priority      int32           `json:"priority"`
	Criteria      json.RawMessage `json:"criteria"`
	RetrySettings json.RawMessage `json:"retry_settings"`
	Object        string          `json:"object"`
}
type ListRequestParams struct {
	Limit  *int32 `json:"limit,omitempty"`
	Offset string `json:"offset,omitempty"`
}
