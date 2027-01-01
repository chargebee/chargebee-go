package tests

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/chargebee/chargebee-go/v3"
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/models/estimate"
)

func TestSerializeUpdateSubscriptionForItemsDiscounts(t *testing.T) {
	remove := &estimate.UpdateSubscriptionForItemsDiscountParams{
		Id:            "discount_1",
		OperationType: enum.OperationTypeRemove,
	}
	add := &estimate.UpdateSubscriptionForItemsDiscountParams{
		OperationType: enum.OperationTypeAdd,
		ApplyOn:       enum.ApplyOnInvoiceAmount,
		DurationType:  enum.DurationTypeForever,
		Percentage:    chargebee.Float64(10),
	}

	tests := []struct {
		name      string
		discounts []*estimate.UpdateSubscriptionForItemsDiscountParams
		want      url.Values
	}{
		{
			name:      "remove omits unset discount fields",
			discounts: []*estimate.UpdateSubscriptionForItemsDiscountParams{remove},
			want: url.Values{
				"subscription[id]":             {"sub_1"},
				"discounts[id][0]":             {"discount_1"},
				"discounts[operation_type][0]": {"remove"},
			},
		},
		{
			name:      "add keeps explicitly set duration and application",
			discounts: []*estimate.UpdateSubscriptionForItemsDiscountParams{add},
			want: url.Values{
				"subscription[id]":             {"sub_1"},
				"discounts[operation_type][0]": {"add"},
				"discounts[apply_on][0]":       {"invoice_amount"},
				"discounts[duration_type][0]":  {"forever"},
				"discounts[percentage][0]":     {"10"},
			},
		},
		{
			name:      "mixed operation preserves discount indices",
			discounts: []*estimate.UpdateSubscriptionForItemsDiscountParams{remove, add},
			want: url.Values{
				"subscription[id]":             {"sub_1"},
				"discounts[id][0]":             {"discount_1"},
				"discounts[operation_type][0]": {"remove"},
				"discounts[operation_type][1]": {"add"},
				"discounts[apply_on][1]":       {"invoice_amount"},
				"discounts[duration_type][1]":  {"forever"},
				"discounts[percentage][1]":     {"10"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := &estimate.UpdateSubscriptionForItemsRequestParams{
				Subscription: &estimate.UpdateSubscriptionForItemsSubscriptionParams{Id: "sub_1"},
				Discounts:    tt.discounts,
			}
			got := chargebee.SerializeParams(params)
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("serialized request = %v; want %v", *got, tt.want)
			}
		})
	}
}
