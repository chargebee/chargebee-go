package enum

type ApplicabilityOperator string

const (
	ApplicabilityOperatorIs       ApplicabilityOperator = "is"
	ApplicabilityOperatorIn       ApplicabilityOperator = "in"
	ApplicabilityOperatorContains ApplicabilityOperator = "contains"
)
