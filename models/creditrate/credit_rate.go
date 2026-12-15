package creditrate

import (
	creditRateEnum "github.com/chargebee/chargebee-go/v3/models/creditrate/enum"
)

type CreditRate struct {
	Id                  string                         `json:"id"`
	MeteredFeatureId    string                         `json:"metered_feature_id"`
	CreditUnitId        string                         `json:"credit_unit_id"`
	Unit                string                         `json:"unit"`
	Status              creditRateEnum.Status          `json:"status"`
	ConversionModel     creditRateEnum.ConversionModel `json:"conversion_model"`
	PackageSize         float64                        `json:"package_size"`
	CreditCost          float64                        `json:"credit_cost"`
	ChangeOption        creditRateEnum.ChangeOption    `json:"change_option"`
	EffectiveFrom       int64                          `json:"effective_from"`
	EffectiveTo         int64                          `json:"effective_to"`
	Version             int64                          `json:"version"`
	ResourceVersion     int64                          `json:"resource_version"`
	UpdatedAt           int64                          `json:"updated_at"`
	Note                string                         `json:"note"`
	CreatedBy           string                         `json:"created_by"`
	CreatedAt           int64                          `json:"created_at"`
	UpdatedBy           string                         `json:"updated_by"`
	VersionStatus       creditRateEnum.VersionStatus   `json:"version_status"`
	ScheduledCreditRate *ScheduledCreditRate           `json:"scheduled_credit_rate"`
	Object              string                         `json:"object"`
}
type ScheduledCreditRate struct {
	Id               string                                            `json:"id"`
	MeteredFeatureId string                                            `json:"metered_feature_id"`
	CreditUnitId     string                                            `json:"credit_unit_id"`
	Unit             string                                            `json:"unit"`
	Status           creditRateEnum.ScheduledCreditRateStatus          `json:"status"`
	ConversionModel  creditRateEnum.ScheduledCreditRateConversionModel `json:"conversion_model"`
	PackageSize      float64                                           `json:"package_size"`
	CreditCost       float64                                           `json:"credit_cost"`
	ChangeOption     creditRateEnum.ScheduledCreditRateChangeOption    `json:"change_option"`
	EffectiveFrom    int64                                             `json:"effective_from"`
	EffectiveTo      int64                                             `json:"effective_to"`
	Version          int64                                             `json:"version"`
	UpdatedAt        int64                                             `json:"updated_at"`
	Note             string                                            `json:"note"`
	CreatedBy        string                                            `json:"created_by"`
	CreatedAt        int64                                             `json:"created_at"`
	UpdatedBy        string                                            `json:"updated_by"`
	Object           string                                            `json:"object"`
}
type CreateCreditRateRequestParams struct {
	CreditUnitId    string                         `json:"credit_unit_id"`
	ConversionModel creditRateEnum.ConversionModel `json:"conversion_model"`
	PackageSize     *float64                       `json:"package_size,omitempty"`
	CreditCost      *float64                       `json:"credit_cost"`
	Note            string                         `json:"note,omitempty"`
}
type UpdateCreditRateRequestParams struct {
	ChangeOption    creditRateEnum.ChangeOption    `json:"change_option"`
	EffectiveFrom   *int64                         `json:"effective_from,omitempty"`
	ConversionModel creditRateEnum.ConversionModel `json:"conversion_model,omitempty"`
	PackageSize     *float64                       `json:"package_size,omitempty"`
	CreditCost      *float64                       `json:"credit_cost,omitempty"`
	Note            string                         `json:"note,omitempty"`
}
type CancelScheduledCreditRateChangeRequestParams struct {
	Version *int64 `json:"version"`
}
type ListCreditRateVersionsForMeteredFeatureRequestParams struct {
	Limit  *int32 `json:"limit,omitempty"`
	Offset string `json:"offset,omitempty"`
}
