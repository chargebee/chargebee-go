package enum

type PreferenceGroup string

const (
	PreferenceGroupUnbilledCharges                    PreferenceGroup = "unbilled_charges"
	PreferenceGroupUpdateSubscriptions                PreferenceGroup = "update_subscriptions"
	PreferenceGroupBackdatingSubscriptionsAndInvoices PreferenceGroup = "backdating_subscriptions_and_invoices"
	PreferenceGroupSubscriptionReactivation           PreferenceGroup = "subscription_reactivation"
	PreferenceGroupTrialEndActions                    PreferenceGroup = "trial_end_actions"
	PreferenceGroupFlexibleMonthlyRecurringRevenue    PreferenceGroup = "flexible_monthly_recurring_revenue"
	PreferenceGroupPauseSubscription                  PreferenceGroup = "pause_subscription"
	PreferenceGroupSubCancelation                     PreferenceGroup = "sub_cancelation"
	PreferenceGroupGiftSubscription                   PreferenceGroup = "gift_subscription"
	PreferenceGroupAccountHierarchy                   PreferenceGroup = "account_hierarchy"
	PreferenceGroupBillingCouponPreferences           PreferenceGroup = "billing_coupon_preferences"
	PreferenceGroupPriceOverride                      PreferenceGroup = "price_override"
	PreferenceGroupContractTerms                      PreferenceGroup = "contract_terms"
	PreferenceGroupConsolidatedInvoicing              PreferenceGroup = "consolidated_invoicing"
	PreferenceGroupAdvancedInvoices                   PreferenceGroup = "advanced_invoices"
	PreferenceGroupAutoAdjustLowAmountDueInvoices     PreferenceGroup = "auto_adjust_low_amount_due_invoices"
)
