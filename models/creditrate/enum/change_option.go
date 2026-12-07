package enum

type ChangeOption string

const (
	ChangeOptionGrandfathered ChangeOption = "grandfathered"
	ChangeOptionEndOfTerm     ChangeOption = "end_of_term"
	ChangeOptionImmediately   ChangeOption = "immediately"
)
