package subscriptioncreditrate

import (
	"github.com/chargebee/chargebee-go/v3/filter"
	subscriptionCreditRateEnum "github.com/chargebee/chargebee-go/v3/models/subscriptioncreditrate/enum"
)

type SubscriptionCreditRate struct {
	Id                  string                                     `json:"id"`
	MeteredFeatureId    string                                     `json:"metered_feature_id"`
	CreditUnitId        string                                     `json:"credit_unit_id"`
	Unit                string                                     `json:"unit"`
	Status              subscriptionCreditRateEnum.Status          `json:"status"`
	ConversionModel     subscriptionCreditRateEnum.ConversionModel `json:"conversion_model"`
	PackageSize         float64                                    `json:"package_size"`
	CreditCost          float64                                    `json:"credit_cost"`
	ChangeOption        subscriptionCreditRateEnum.ChangeOption    `json:"change_option"`
	EffectiveFrom       int64                                      `json:"effective_from"`
	EffectiveTo         int64                                      `json:"effective_to"`
	Version             int64                                      `json:"version"`
	ResourceVersion     int64                                      `json:"resource_version"`
	UpdatedAt           int64                                      `json:"updated_at"`
	Note                string                                     `json:"note"`
	CreatedBy           string                                     `json:"created_by"`
	CreatedAt           int64                                      `json:"created_at"`
	UpdatedBy           string                                     `json:"updated_by"`
	SubscriptionId      string                                     `json:"subscription_id"`
	IsOverridden        bool                                       `json:"is_overridden"`
	CreditRateVersion   int64                                      `json:"credit_rate_version"`
	VersionStatus       subscriptionCreditRateEnum.VersionStatus   `json:"version_status"`
	ScheduledCreditRate *ScheduledCreditRate                       `json:"scheduled_credit_rate"`
	ScheduledOverride   *ScheduledOverride                         `json:"scheduled_override"`
	Object              string                                     `json:"object"`
}
type ScheduledCreditRate struct {
	Id               string                                                        `json:"id"`
	MeteredFeatureId string                                                        `json:"metered_feature_id"`
	CreditUnitId     string                                                        `json:"credit_unit_id"`
	Unit             string                                                        `json:"unit"`
	Status           subscriptionCreditRateEnum.ScheduledCreditRateStatus          `json:"status"`
	ConversionModel  subscriptionCreditRateEnum.ScheduledCreditRateConversionModel `json:"conversion_model"`
	PackageSize      float64                                                       `json:"package_size"`
	CreditCost       float64                                                       `json:"credit_cost"`
	ChangeOption     subscriptionCreditRateEnum.ScheduledCreditRateChangeOption    `json:"change_option"`
	EffectiveFrom    int64                                                         `json:"effective_from"`
	EffectiveTo      int64                                                         `json:"effective_to"`
	Version          int64                                                         `json:"version"`
	UpdatedAt        int64                                                         `json:"updated_at"`
	Note             string                                                        `json:"note"`
	CreatedBy        string                                                        `json:"created_by"`
	CreatedAt        int64                                                         `json:"created_at"`
	UpdatedBy        string                                                        `json:"updated_by"`
	Object           string                                                        `json:"object"`
}
type ScheduledOverride struct {
	Id                string                                                      `json:"id"`
	MeteredFeatureId  string                                                      `json:"metered_feature_id"`
	CreditUnitId      string                                                      `json:"credit_unit_id"`
	Unit              string                                                      `json:"unit"`
	ConversionModel   subscriptionCreditRateEnum.ScheduledOverrideConversionModel `json:"conversion_model"`
	PackageSize       float64                                                     `json:"package_size"`
	CreditCost        float64                                                     `json:"credit_cost"`
	EffectiveFrom     int64                                                       `json:"effective_from"`
	Version           int64                                                       `json:"version"`
	UpdatedAt         int64                                                       `json:"updated_at"`
	Note              string                                                      `json:"note"`
	CreatedBy         string                                                      `json:"created_by"`
	CreatedAt         int64                                                       `json:"created_at"`
	UpdatedBy         string                                                      `json:"updated_by"`
	Deleted           bool                                                        `json:"deleted"`
	SubscriptionId    string                                                      `json:"subscription_id"`
	CreditRateVersion int64                                                       `json:"credit_rate_version"`
	Object            string                                                      `json:"object"`
}
type ListSubscriptionCreditRatesForSubscriptionRequestParams struct {
	Limit            *int32                `json:"limit,omitempty"`
	Offset           string                `json:"offset,omitempty"`
	MeteredFeatureId *filter.StringFilter  `json:"metered_feature_id,omitempty"`
	CreditUnitId     *filter.StringFilter  `json:"credit_unit_id,omitempty"`
	Status           *filter.EnumFilter    `json:"status,omitempty"`
	IsOverridden     *filter.BooleanFilter `json:"is_overridden,omitempty"`
	SortBy           *filter.SortFilter    `json:"sort_by,omitempty"`
}
