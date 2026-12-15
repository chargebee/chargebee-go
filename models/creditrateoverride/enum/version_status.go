package enum

type VersionStatus string

const (
	VersionStatusScheduled  VersionStatus = "scheduled"
	VersionStatusCurrent    VersionStatus = "current"
	VersionStatusSuperseded VersionStatus = "superseded"
)
