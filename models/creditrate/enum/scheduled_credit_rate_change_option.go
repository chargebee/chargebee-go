package enum

type ScheduledCreditRateChangeOption string

const (
	ScheduledCreditRateChangeOptionGrandfathered ScheduledCreditRateChangeOption = "grandfathered"
	ScheduledCreditRateChangeOptionEndOfTerm     ScheduledCreditRateChangeOption = "end_of_term"
	ScheduledCreditRateChangeOptionImmediately   ScheduledCreditRateChangeOption = "immediately"
)
