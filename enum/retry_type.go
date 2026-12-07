package enum

type RetryType string

const (
	RetryTypeAutoCollect      RetryType = "auto_collect"
	RetryTypeOffline          RetryType = "offline"
	RetryTypeDirectDebit      RetryType = "direct_debit"
	RetryTypeRealTimePayments RetryType = "real_time_payments"
)
