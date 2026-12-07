package enum

type AccessMode string

const (
	AccessModeReadWrite AccessMode = "read_write"
	AccessModeReadOnly  AccessMode = "read_only"
)
