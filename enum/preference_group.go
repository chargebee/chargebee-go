package enum

type PreferenceGroup string

const (
	PreferenceGroupUnbilledCharges                    PreferenceGroup = "unbilled_charges"
	PreferenceGroupUpdateSubscriptions                PreferenceGroup = "update_subscriptions"
	PreferenceGroupBackdatingSubscriptionsAndInvoices PreferenceGroup = "backdating_subscriptions_and_invoices"
	PreferenceGroupSubscriptionReactivation           PreferenceGroup = "subscription_reactivation"
	PreferenceGroupTrialEndActions                    PreferenceGroup = "trial_end_actions"
)
