package creditrateoverride

import (
	creditRateOverrideEnum "github.com/chargebee/chargebee-go/v3/models/creditrateoverride/enum"
)

type CreditRateOverride struct {
	Id                string                                 `json:"id"`
	MeteredFeatureId  string                                 `json:"metered_feature_id"`
	CreditUnitId      string                                 `json:"credit_unit_id"`
	Unit              string                                 `json:"unit"`
	ConversionModel   creditRateOverrideEnum.ConversionModel `json:"conversion_model"`
	PackageSize       float64                                `json:"package_size"`
	CreditCost        float64                                `json:"credit_cost"`
	EffectiveFrom     int64                                  `json:"effective_from"`
	Version           int64                                  `json:"version"`
	ResourceVersion   int64                                  `json:"resource_version"`
	UpdatedAt         int64                                  `json:"updated_at"`
	Note              string                                 `json:"note"`
	CreatedBy         string                                 `json:"created_by"`
	CreatedAt         int64                                  `json:"created_at"`
	UpdatedBy         string                                 `json:"updated_by"`
	Deleted           bool                                   `json:"deleted"`
	SubscriptionId    string                                 `json:"subscription_id"`
	CreditRateVersion int64                                  `json:"credit_rate_version"`
	VersionStatus     creditRateOverrideEnum.VersionStatus   `json:"version_status"`
	ScheduledOverride *ScheduledOverride                     `json:"scheduled_override"`
	Object            string                                 `json:"object"`
}
type ScheduledOverride struct {
	Id                string                                                  `json:"id"`
	MeteredFeatureId  string                                                  `json:"metered_feature_id"`
	CreditUnitId      string                                                  `json:"credit_unit_id"`
	Unit              string                                                  `json:"unit"`
	ConversionModel   creditRateOverrideEnum.ScheduledOverrideConversionModel `json:"conversion_model"`
	PackageSize       float64                                                 `json:"package_size"`
	CreditCost        float64                                                 `json:"credit_cost"`
	EffectiveFrom     int64                                                   `json:"effective_from"`
	Version           int64                                                   `json:"version"`
	UpdatedAt         int64                                                   `json:"updated_at"`
	Note              string                                                  `json:"note"`
	CreatedBy         string                                                  `json:"created_by"`
	CreatedAt         int64                                                   `json:"created_at"`
	UpdatedBy         string                                                  `json:"updated_by"`
	Deleted           bool                                                    `json:"deleted"`
	SubscriptionId    string                                                  `json:"subscription_id"`
	CreditRateVersion int64                                                   `json:"credit_rate_version"`
	Object            string                                                  `json:"object"`
}
type SetCreditRateOverrideRequestParams struct {
	SubscriptionId  string                                 `json:"subscription_id"`
	ConversionModel creditRateOverrideEnum.ConversionModel `json:"conversion_model"`
	PackageSize     *float64                               `json:"package_size,omitempty"`
	CreditCost      *float64                               `json:"credit_cost"`
	EffectiveFrom   *int64                                 `json:"effective_from,omitempty"`
	Note            string                                 `json:"note,omitempty"`
}
type RetrieveCreditRateOverrideRequestParams struct {
	SubscriptionId string `json:"subscription_id"`
}
type RemoveCreditRateOverrideRequestParams struct {
	SubscriptionId string `json:"subscription_id"`
	Note           string `json:"note,omitempty"`
}
type CancelScheduledCreditRateOverrideChangeRequestParams struct {
	SubscriptionId string `json:"subscription_id"`
	Version        *int64 `json:"version"`
}
