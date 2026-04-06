package util

const (
	OUTSTANDING_PAYMENT              = "outstanding_payment"
	OUTSTANDING_PAYMENT_BODY         = "We wanted to remind you that a payment of ${{.balance}} is still outstanding. Please pay within {{.days}} days for uniterrupted service."
	SUSPENDED_EMAIL                  = "suspended_email"
	SUSPENDED_EMAIL_BODY             = "We are writing to inform you that your service with us has been suspended due to non-payment. Please pay due amount of ${{.balance}} to resume your services."
	THRESHOLD_LIMIT_EXCEED           = "threshold_limit_exceed"
	THRESHOLD_LIMIT_EXCEED_BODY      = "We wanted to bring to your attention that your billing amount of ${{.totalCost}} has surpassed the payment threshold limit of ${{.thresholdLimit}}."
	RESOURCE_DELETION_EMAIL          = "resource_deletion_email"
	RESOURCE_DELETION_EMAIL_BODY     = "We are writing to inform you that your service with us has been suspended and all the resources has been terminated due to non-payment."
	TERMINATION_REMAINDER_EMAIL      = "termination_reminder_email"
	TERMINATION_REMAINDER_EMAIL_BODY = "We wanted to remind you that a payment of ${{.balance}} is still outstanding. Please pay within {{.days}} days otherwise your service will be terminated due to non-payment."
)
