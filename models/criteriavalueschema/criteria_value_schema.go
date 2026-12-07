package criteriavalueschema

import (
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/models/allowedvalue"
	"github.com/chargebee/chargebee-go/v3/models/item"
)

type CriteriaValueSchema struct {
	Type          enum.Type                    `json:"type"`
	MinValue      int64                        `json:"min_value"`
	MaxValue      int64                        `json:"max_value"`
	MinChars      int32                        `json:"min_chars"`
	MaxChars      int32                        `json:"max_chars"`
	MinSize       int32                        `json:"min_size"`
	MaxSize       int32                        `json:"max_size"`
	AllowedValues []*allowedvalue.AllowedValue `json:"allowed_values"`
	Items         *item.Item                   `json:"items"`
	Object        string                       `json:"object"`
}
