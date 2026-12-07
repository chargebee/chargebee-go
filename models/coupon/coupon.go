package coupon

import (
	"encoding/json"
	"github.com/chargebee/chargebee-go/v3/enum"
	"github.com/chargebee/chargebee-go/v3/filter"
	couponEnum "github.com/chargebee/chargebee-go/v3/models/coupon/enum"
)

type Coupon struct {
	Id                 string                  `json:"id"`
	Name               string                  `json:"name"`
	InvoiceName        string                  `json:"invoice_name"`
	DiscountType       couponEnum.DiscountType `json:"discount_type"`
	DiscountPercentage float64                 `json:"discount_percentage"`
	DiscountAmount     int64                   `json:"discount_amount"`
	DiscountQuantity   int32                   `json:"discount_quantity"`
	CurrencyCode       string                  `json:"currency_code"`
	DurationType       couponEnum.DurationType `json:"duration_type"`
	//Deprecated: this field is deprecated
	DurationMonth  int32             `json:"duration_month"`
	ValidFrom      int64             `json:"valid_from"`
	ValidTill      int64             `json:"valid_till"`
	MaxRedemptions int32             `json:"max_redemptions"`
	Status         couponEnum.Status `json:"status"`
	//Deprecated: this field is deprecated
	ApplyDiscountOn        couponEnum.ApplyDiscountOn `json:"apply_discount_on"`
	ApplyOn                couponEnum.ApplyOn         `json:"apply_on"`
	PlanConstraint         couponEnum.PlanConstraint  `json:"plan_constraint"`
	AddonConstraint        couponEnum.AddonConstraint `json:"addon_constraint"`
	CreatedAt              int64                      `json:"created_at"`
	ArchivedAt             int64                      `json:"archived_at"`
	ResourceVersion        int64                      `json:"resource_version"`
	UpdatedAt              int64                      `json:"updated_at"`
	IncludedInMrr          bool                       `json:"included_in_mrr"`
	Period                 int32                      `json:"period"`
	PeriodUnit             enum.PeriodUnit            `json:"period_unit"`
	PlanIds                []string                   `json:"plan_ids"`
	AddonIds               []string                   `json:"addon_ids"`
	ItemConstraints        []*ItemConstraint          `json:"item_constraints"`
	ItemConstraintCriteria []*ItemConstraintCriteria  `json:"item_constraint_criteria"`
	AccountingDetail       *AccountingDetail          `json:"accounting_detail"`
	Redemptions            int32                      `json:"redemptions"`
	InvoiceNotes           string                     `json:"invoice_notes"`
	MetaData               json.RawMessage            `json:"meta_data"`
	CouponConstraints      []*CouponConstraint        `json:"coupon_constraints"`
	Deleted                bool                       `json:"deleted"`
	CustomField            map[string]interface{}     `json:"custom_field"`
	Object                 string                     `json:"object"`
}
type ItemConstraint struct {
	ItemType     couponEnum.ItemConstraintItemType   `json:"item_type"`
	Constraint   couponEnum.ItemConstraintConstraint `json:"constraint"`
	ItemPriceIds json.RawMessage                     `json:"item_price_ids"`
	Object       string                              `json:"object"`
}
type ItemConstraintCriteria struct {
	ItemType         couponEnum.ItemConstraintCriteriaItemType `json:"item_type"`
	Currencies       json.RawMessage                           `json:"currencies"`
	ItemFamilyIds    json.RawMessage                           `json:"item_family_ids"`
	ItemPricePeriods json.RawMessage                           `json:"item_price_periods"`
	Object           string                                    `json:"object"`
}
type AccountingDetail struct {
	Sku                 string `json:"sku"`
	AccountingCode      string `json:"accounting_code"`
	AccountingCategory1 string `json:"accounting_category1"`
	AccountingCategory2 string `json:"accounting_category2"`
	AccountingCategory3 string `json:"accounting_category3"`
	AccountingCategory4 string `json:"accounting_category4"`
	Object              string `json:"object"`
}
type CouponConstraint struct {
	EntityType couponEnum.CouponConstraintEntityType `json:"entity_type"`
	Type       couponEnum.CouponConstraintType       `json:"type"`
	Value      string                                `json:"value"`
	Object     string                                `json:"object"`
}
type CreateRequestParams struct {
	Id                 string                     `json:"id"`
	Name               string                     `json:"name"`
	InvoiceName        string                     `json:"invoice_name,omitempty"`
	DiscountType       couponEnum.DiscountType    `json:"discount_type,omitempty"`
	DiscountAmount     *int64                     `json:"discount_amount,omitempty"`
	CurrencyCode       string                     `json:"currency_code,omitempty"`
	DiscountPercentage *float64                   `json:"discount_percentage,omitempty"`
	DiscountQuantity   *int32                     `json:"discount_quantity,omitempty"`
	ApplyOn            couponEnum.ApplyOn         `json:"apply_on"`
	DurationType       couponEnum.DurationType    `json:"duration_type,omitempty"`
	DurationMonth      *int32                     `json:"duration_month,omitempty"`
	ValidTill          *int64                     `json:"valid_till,omitempty"`
	MaxRedemptions     *int32                     `json:"max_redemptions,omitempty"`
	InvoiceNotes       string                     `json:"invoice_notes,omitempty"`
	MetaData           map[string]interface{}     `json:"meta_data,omitempty"`
	IncludedInMrr      *bool                      `json:"included_in_mrr,omitempty"`
	Period             *int32                     `json:"period,omitempty"`
	PeriodUnit         enum.PeriodUnit            `json:"period_unit,omitempty"`
	PlanConstraint     couponEnum.PlanConstraint  `json:"plan_constraint,omitempty"`
	AddonConstraint    couponEnum.AddonConstraint `json:"addon_constraint,omitempty"`
	PlanIds            []string                   `json:"plan_ids,omitempty"`
	AddonIds           []string                   `json:"addon_ids,omitempty"`
	Status             couponEnum.Status          `json:"status,omitempty"`
}
type CreateForItemsRequestParams struct {
	Id                     string                                        `json:"id"`
	Name                   string                                        `json:"name"`
	InvoiceName            string                                        `json:"invoice_name,omitempty"`
	DiscountType           couponEnum.DiscountType                       `json:"discount_type,omitempty"`
	DiscountAmount         *int64                                        `json:"discount_amount,omitempty"`
	CurrencyCode           string                                        `json:"currency_code,omitempty"`
	DiscountPercentage     *float64                                      `json:"discount_percentage,omitempty"`
	DiscountQuantity       *int32                                        `json:"discount_quantity,omitempty"`
	ApplyOn                couponEnum.ApplyOn                            `json:"apply_on"`
	DurationType           couponEnum.DurationType                       `json:"duration_type,omitempty"`
	DurationMonth          *int32                                        `json:"duration_month,omitempty"`
	ValidFrom              *int64                                        `json:"valid_from,omitempty"`
	ValidTill              *int64                                        `json:"valid_till,omitempty"`
	MaxRedemptions         *int32                                        `json:"max_redemptions,omitempty"`
	InvoiceNotes           string                                        `json:"invoice_notes,omitempty"`
	MetaData               map[string]interface{}                        `json:"meta_data,omitempty"`
	IncludedInMrr          *bool                                         `json:"included_in_mrr,omitempty"`
	Period                 *int32                                        `json:"period,omitempty"`
	PeriodUnit             enum.PeriodUnit                               `json:"period_unit,omitempty"`
	ItemConstraints        []*CreateForItemsItemConstraintParams         `json:"item_constraints,omitempty"`
	ItemConstraintCriteria []*CreateForItemsItemConstraintCriteriaParams `json:"item_constraint_criteria,omitempty"`
	AccountingDetail       *CreateForItemsAccountingDetailParams         `json:"accounting_detail,omitempty"`
	Status                 couponEnum.Status                             `json:"status,omitempty"`
	CouponConstraints      []*CreateForItemsCouponConstraintParams       `json:"coupon_constraints,omitempty"`
}
type CreateForItemsItemConstraintParams struct {
	Constraint   couponEnum.ItemConstraintConstraint `json:"constraint"`
	ItemType     couponEnum.ItemConstraintItemType   `json:"item_type"`
	ItemPriceIds []interface{}                       `json:"item_price_ids,omitempty"`
}
type CreateForItemsItemConstraintCriteriaParams struct {
	ItemType         couponEnum.ItemConstraintCriteriaItemType `json:"item_type,omitempty"`
	ItemFamilyIds    []interface{}                             `json:"item_family_ids,omitempty"`
	Currencies       []interface{}                             `json:"currencies,omitempty"`
	ItemPricePeriods []interface{}                             `json:"item_price_periods,omitempty"`
}
type CreateForItemsAccountingDetailParams struct {
	Sku                 string `json:"sku,omitempty"`
	AccountingCode      string `json:"accounting_code,omitempty"`
	AccountingCategory1 string `json:"accounting_category1,omitempty"`
	AccountingCategory2 string `json:"accounting_category2,omitempty"`
	AccountingCategory3 string `json:"accounting_category3,omitempty"`
	AccountingCategory4 string `json:"accounting_category4,omitempty"`
}
type CreateForItemsCouponConstraintParams struct {
	EntityType couponEnum.CouponConstraintEntityType `json:"entity_type"`
	Type       couponEnum.CouponConstraintType       `json:"type"`
	Value      string                                `json:"value,omitempty"`
}
type UpdateForItemsRequestParams struct {
	Name                   string                                        `json:"name,omitempty"`
	InvoiceName            string                                        `json:"invoice_name,omitempty"`
	DiscountType           couponEnum.DiscountType                       `json:"discount_type,omitempty"`
	DiscountAmount         *int64                                        `json:"discount_amount,omitempty"`
	CurrencyCode           string                                        `json:"currency_code,omitempty"`
	DiscountPercentage     *float64                                      `json:"discount_percentage,omitempty"`
	DiscountQuantity       *int32                                        `json:"discount_quantity,omitempty"`
	ApplyOn                couponEnum.ApplyOn                            `json:"apply_on,omitempty"`
	DurationType           couponEnum.DurationType                       `json:"duration_type,omitempty"`
	DurationMonth          *int32                                        `json:"duration_month,omitempty"`
	ValidFrom              *int64                                        `json:"valid_from,omitempty"`
	ValidTill              *int64                                        `json:"valid_till,omitempty"`
	MaxRedemptions         *int32                                        `json:"max_redemptions,omitempty"`
	InvoiceNotes           string                                        `json:"invoice_notes,omitempty"`
	MetaData               map[string]interface{}                        `json:"meta_data,omitempty"`
	IncludedInMrr          *bool                                         `json:"included_in_mrr,omitempty"`
	Period                 *int32                                        `json:"period,omitempty"`
	PeriodUnit             enum.PeriodUnit                               `json:"period_unit,omitempty"`
	ItemConstraints        []*UpdateForItemsItemConstraintParams         `json:"item_constraints,omitempty"`
	ItemConstraintCriteria []*UpdateForItemsItemConstraintCriteriaParams `json:"item_constraint_criteria,omitempty"`
	AccountingDetail       *UpdateForItemsAccountingDetailParams         `json:"accounting_detail,omitempty"`
	CouponConstraints      []*UpdateForItemsCouponConstraintParams       `json:"coupon_constraints,omitempty"`
}
type UpdateForItemsItemConstraintParams struct {
	Constraint   couponEnum.ItemConstraintConstraint `json:"constraint"`
	ItemType     couponEnum.ItemConstraintItemType   `json:"item_type"`
	ItemPriceIds []interface{}                       `json:"item_price_ids,omitempty"`
}
type UpdateForItemsItemConstraintCriteriaParams struct {
	ItemType         couponEnum.ItemConstraintCriteriaItemType `json:"item_type,omitempty"`
	ItemFamilyIds    []interface{}                             `json:"item_family_ids,omitempty"`
	Currencies       []interface{}                             `json:"currencies,omitempty"`
	ItemPricePeriods []interface{}                             `json:"item_price_periods,omitempty"`
}
type UpdateForItemsAccountingDetailParams struct {
	Sku                 string `json:"sku,omitempty"`
	AccountingCode      string `json:"accounting_code,omitempty"`
	AccountingCategory1 string `json:"accounting_category1,omitempty"`
	AccountingCategory2 string `json:"accounting_category2,omitempty"`
	AccountingCategory3 string `json:"accounting_category3,omitempty"`
	AccountingCategory4 string `json:"accounting_category4,omitempty"`
}
type UpdateForItemsCouponConstraintParams struct {
	EntityType couponEnum.CouponConstraintEntityType `json:"entity_type"`
	Type       couponEnum.CouponConstraintType       `json:"type"`
	Value      string                                `json:"value,omitempty"`
}
type ListRequestParams struct {
	Limit                  *int32                  `json:"limit,omitempty"`
	Offset                 string                  `json:"offset,omitempty"`
	Id                     *filter.StringFilter    `json:"id,omitempty"`
	Name                   *filter.StringFilter    `json:"name,omitempty"`
	DiscountType           *filter.EnumFilter      `json:"discount_type,omitempty"`
	DurationType           *filter.EnumFilter      `json:"duration_type,omitempty"`
	Status                 *filter.EnumFilter      `json:"status,omitempty"`
	ApplyOn                *filter.EnumFilter      `json:"apply_on,omitempty"`
	CreatedAt              *filter.TimestampFilter `json:"created_at,omitempty"`
	UpdatedAt              *filter.TimestampFilter `json:"updated_at,omitempty"`
	SortBy                 *filter.SortFilter      `json:"sort_by,omitempty"`
	CurrencyCode           *filter.StringFilter    `json:"currency_code,omitempty"`
	ApplicableItemPriceIds *filter.StringFilter    `json:"applicable_item_price_ids,omitempty"`
}
type UpdateRequestParams struct {
	Name               string                     `json:"name,omitempty"`
	InvoiceName        string                     `json:"invoice_name,omitempty"`
	DiscountType       couponEnum.DiscountType    `json:"discount_type,omitempty"`
	DiscountAmount     *int64                     `json:"discount_amount,omitempty"`
	CurrencyCode       string                     `json:"currency_code,omitempty"`
	DiscountPercentage *float64                   `json:"discount_percentage,omitempty"`
	DiscountQuantity   *int32                     `json:"discount_quantity,omitempty"`
	ApplyOn            couponEnum.ApplyOn         `json:"apply_on,omitempty"`
	DurationType       couponEnum.DurationType    `json:"duration_type,omitempty"`
	DurationMonth      *int32                     `json:"duration_month,omitempty"`
	ValidTill          *int64                     `json:"valid_till,omitempty"`
	MaxRedemptions     *int32                     `json:"max_redemptions,omitempty"`
	InvoiceNotes       string                     `json:"invoice_notes,omitempty"`
	MetaData           map[string]interface{}     `json:"meta_data,omitempty"`
	IncludedInMrr      *bool                      `json:"included_in_mrr,omitempty"`
	Period             *int32                     `json:"period,omitempty"`
	PeriodUnit         enum.PeriodUnit            `json:"period_unit,omitempty"`
	PlanConstraint     couponEnum.PlanConstraint  `json:"plan_constraint,omitempty"`
	AddonConstraint    couponEnum.AddonConstraint `json:"addon_constraint,omitempty"`
	PlanIds            []string                   `json:"plan_ids,omitempty"`
	AddonIds           []string                   `json:"addon_ids,omitempty"`
}
type CopyRequestParams struct {
	FromSite       string `json:"from_site"`
	IdAtFromSite   string `json:"id_at_from_site"`
	Id             string `json:"id,omitempty"`
	ForSiteMerging *bool  `json:"for_site_merging,omitempty"`
}
