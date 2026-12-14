package api

import (
	"fmt"
	"time"
)

const (
	MinimumCreditPurchaseCents int64 = 2000
	MaximumCreditPurchaseCents int64 = 99_999_999
	MinimumAutoRebillCents     int64 = 2500
	MaximumAutoRebillCents     int64 = 99_999_999

	// MinimumAutoRebillThresholdCents leaves a small buffer before a zero-balance deletion limit.
	MinimumAutoRebillThresholdCents int64 = 500

	PurchaseSettlementWarning = "Credits are added only after payment succeeds. " +
		"Bank-account and other delayed payment methods can take several days. " +
		"If your balance reaches its minimum before payment succeeds, resources subject to automatic release " +
		"and their data can be permanently deleted. Use an instant payment method or purchase early."
	AutomaticRebillSettlementWarning = "Credits are added only " +
		"after payment succeeds, so you must set a trigger, amount, and monthly cap sufficient to cover expected usage " +
		"until payment clears. ACH Direct Debit may take up to four business days to confirm. " +
		"If your balance reaches the minimum first, resources subject to automatic release and their data " +
		"can be permanently deleted."
)

const monthlyCapPointer = "/monthly_cap_cents"

// PurchaseTeamCreditsRequest represents a request to purchase credits for a team
// swagger:model PurchaseTeamCreditsRequest
type PurchaseTeamCreditsRequest struct {
	// The amount to purchase in US cents (100 = $1.00)
	// required: true
	// minimum: 2000
	// maximum: 99999999
	// example: 10000
	Cents int64 `json:"cents"`
}

func (r PurchaseTeamCreditsRequest) Validate() error {
	if r.Cents < MinimumCreditPurchaseCents {
		return &FieldError{
			Pointer: "/cents",
			Detail:  fmt.Sprintf("amount must be at least %d cents ($20.00)", MinimumCreditPurchaseCents),
		}
	}
	if r.Cents > MaximumCreditPurchaseCents {
		return &FieldError{
			Pointer: "/cents",
			Detail:  fmt.Sprintf("amount must not exceed %d cents ($999,999.99)", MaximumCreditPurchaseCents),
		}
	}
	return nil
}

// PurchaseTeamCreditsResponse represents the response to a credits purchase request
// swagger:model PurchaseTeamCreditsResponse
type PurchaseTeamCreditsResponse struct {
	// URL to Stripe Checkout where the customer can complete payment.
	// May be a shortened redirect that expires with the Checkout Session.
	// required: true
	// example: https://checkout.stripe.com/c/pay/cs_test_a1b2c3...
	CheckoutURL string `json:"checkout_url"`

	// Expiration time of the checkout session
	// required: true
	// example: 2025-05-16T15:30:00Z
	ExpiresAt time.Time `json:"expires_at"`
}

type AutomaticRebillState string

const (
	AutomaticRebillDisabled          AutomaticRebillState = "disabled"
	AutomaticRebillEnabled           AutomaticRebillState = "enabled"
	AutomaticRebillPaymentFailed     AutomaticRebillState = "payment_failed"
	AutomaticRebillPaymentProcessing AutomaticRebillState = "payment_processing"
	AutomaticRebillCapped            AutomaticRebillState = "capped"
)

// swagger:model AutomaticRebillSettingsRequest
type AutomaticRebillSettingsRequest struct {
	// Absolute effective balance that triggers an automatic rebill, in US cents. Must be at least $5.00.
	// Independent of the resource-deletion minimum balance, including negative enterprise limits used for manual invoicing.
	// This is the actual balance, not an offset from the team minimum. Must be supplied explicitly, not null.
	// The customer is responsible for leaving enough balance above the team minimum to cover expected usage
	// until payment succeeds. Automatic rebill does not protect resources from minimum-balance deletion, and ACH
	// Direct Debit can take up to four business days to confirm.
	// minimum: 500
	// required: true
	ThresholdCents int64 `json:"threshold_cents"`

	// Configured amount for each automatic rebill, in US cents.
	// The final purchase is limited to the remaining monthly cap allowance and may be less than $25.00.
	// No purchase is attempted when less than $0.50 of allowance remains.
	// required: true
	// minimum: 2500
	// maximum: 99999999
	RebillAmountCents int64 `json:"rebill_amount_cents"`

	// Maximum automatic-rebill cap usage for the team in one UTC calendar month, in US cents.
	// Completed top-ups use the cap unless their unused credits are explicitly voided.
	// required: true
	MonthlyCapCents int64 `json:"monthly_cap_cents"`
}

// Validate checks automatic rebill settings bounds.
//
// The rebill trigger is an absolute balance independent of the team's
// resource-deletion minimum, including negative enterprise limits.
func (r AutomaticRebillSettingsRequest) Validate() error {
	if err := validateRebillThreshold(r.ThresholdCents); err != nil {
		return err
	}
	if err := validateRebillAmount(r.RebillAmountCents); err != nil {
		return err
	}
	if r.MonthlyCapCents < r.RebillAmountCents {
		return &FieldError{Pointer: monthlyCapPointer, Detail: "automatic rebill monthly cap must cover at least one rebill"}
	}
	return nil
}

func validateRebillThreshold(cents int64) error {
	if cents < MinimumAutoRebillThresholdCents {
		return &FieldError{
			Pointer: "/threshold_cents",
			Detail:  fmt.Sprintf("automatic rebill threshold must be at least %d cents", MinimumAutoRebillThresholdCents),
		}
	}
	return nil
}

func validateRebillAmount(cents int64) error {
	const pointer = "/rebill_amount_cents"
	switch {
	case cents < MinimumAutoRebillCents:
		return &FieldError{
			Pointer: pointer,
			Detail:  fmt.Sprintf("automatic rebill amount must be at least %d cents", MinimumAutoRebillCents),
		}
	case cents > MaximumAutoRebillCents:
		return &FieldError{
			Pointer: pointer,
			Detail:  fmt.Sprintf("automatic rebill amount cannot exceed %d cents", MaximumAutoRebillCents),
		}
	}
	return nil
}

// swagger:model AutomaticRebillSettingsUpdate
type AutomaticRebillSettingsUpdate struct {
	// New absolute effective balance trigger in US cents, not an offset from the team minimum. Omit to keep the current value.
	// Must be at least $5.00 regardless of the resource-deletion minimum, including negative enterprise limits.
	// The customer is responsible for leaving enough balance above the team minimum to cover expected usage
	// until payment succeeds. Automatic rebill does not protect resources from minimum-balance deletion, and ACH
	// Direct Debit can take up to four business days to confirm.
	// minimum: 500
	ThresholdCents *int64 `json:"threshold_cents,omitempty"`

	// New configured rebill amount in US cents. Omit to keep the current value.
	// The final purchase is limited to the remaining monthly cap allowance and may be less than $25.00.
	// No purchase is attempted when less than $0.50 of allowance remains.
	// minimum: 2500
	// maximum: 99999999
	RebillAmountCents *int64 `json:"rebill_amount_cents,omitempty"`

	// New automatic-rebill cap for the team per UTC calendar month. Omit to keep the current value.
	MonthlyCapCents *int64 `json:"monthly_cap_cents,omitempty"`
}

func (u AutomaticRebillSettingsUpdate) Empty() bool {
	return u.ThresholdCents == nil && u.RebillAmountCents == nil && u.MonthlyCapCents == nil
}

// Validate checks that at least one field is present and that all supplied
// fields satisfy the automatic rebill bounds. Full cross-field validation
// against unchanged server-side settings happens on the server.
func (u AutomaticRebillSettingsUpdate) Validate() error {
	if u.Empty() {
		return &FieldError{Detail: "At least one automatic rebill setting is required"}
	}
	if u.ThresholdCents != nil {
		if err := validateRebillThreshold(*u.ThresholdCents); err != nil {
			return err
		}
	}
	if u.RebillAmountCents != nil {
		if err := validateRebillAmount(*u.RebillAmountCents); err != nil {
			return err
		}
	}
	if u.MonthlyCapCents != nil {
		if *u.MonthlyCapCents < MinimumAutoRebillCents {
			return &FieldError{
				Pointer: monthlyCapPointer,
				Detail:  fmt.Sprintf("automatic rebill monthly cap must be at least %d cents", MinimumAutoRebillCents),
			}
		}
		if u.RebillAmountCents != nil && *u.MonthlyCapCents < *u.RebillAmountCents {
			return &FieldError{Pointer: monthlyCapPointer, Detail: "automatic rebill monthly cap must cover at least one rebill"}
		}
	}
	return nil
}

// swagger:model AutomaticRebillSetupResponse
type AutomaticRebillSetupResponse struct {
	// URL to Stripe Checkout for authorizing the automatic payment method.
	// May be a shortened redirect that expires with the Checkout Session.
	// required: true
	CheckoutURL string `json:"checkout_url"`

	// Expiration time of the Checkout Session.
	// required: true
	ExpiresAt time.Time `json:"expires_at"`
}

// swagger:model AutomaticRebillSource
type AutomaticRebillSource struct {
	// Display name of the purchaser who authorized automatic rebilling.
	Name string `json:"name"`

	// Email address of the purchaser who authorized automatic rebilling.
	Email Email `json:"email"`
}

// swagger:model AutomaticRebillPaymentMethod
type AutomaticRebillPaymentMethod struct {
	// Stripe payment method type, such as card, us_bank_account, or crypto.
	Type string `json:"type"`

	// Masked customer-facing description containing no more than the payment method type and last four digits.
	Display string `json:"display"`
}

// swagger:model AutomaticRebillInvoice
type AutomaticRebillInvoice struct {
	Number          string    `json:"number"`
	Status          string    `json:"status"`
	AmountPaidCents int64     `json:"amount_paid_cents"`
	CreatedAt       time.Time `json:"created_at"`
}

// swagger:model AutomaticRebillProblem
type AutomaticRebillProblem struct {
	// Customer-facing explanation of a recorded failure or lost authorization.
	Reason string `json:"reason"`

	// Steps a purchaser can take to restore automatic funding.
	RecoveryAction string `json:"recovery_action"`
}

// swagger:model AutomaticRebillStatus
type AutomaticRebillStatus struct {
	// Whether the stored policy enables future automatic attempts. Independent of
	// payment settlement and cap availability; this does not guarantee funding.
	// required: true
	Enabled bool `json:"enabled"`
	// Current operational status. A previous invoice may still be processing when enabled is false.
	State        AutomaticRebillState `json:"state"`
	SetupPending bool                 `json:"setup_pending"`
	// Amounts awaiting Stripe authorization, separate from the active settings.
	PendingSettings *AutomaticRebillSettingsRequest `json:"pending_settings,omitempty"`
	// Recorded payment/setup failure or authorization loss. Durable failure and revocation
	// reasons survive disablement and are cleared by successful setup.
	// Explicit disablement without a recorded problem leaves this absent.
	Problem *AutomaticRebillProblem `json:"problem,omitempty"`

	Source        *AutomaticRebillSource        `json:"source,omitempty"`
	PaymentMethod *AutomaticRebillPaymentMethod `json:"payment_method,omitempty"`
	LastInvoice   *AutomaticRebillInvoice       `json:"last_invoice,omitempty"`

	ThresholdCents    int64 `json:"threshold_cents"`
	RebillAmountCents int64 `json:"rebill_amount_cents"`
	MonthlyCapCents   int64 `json:"monthly_cap_cents"`

	// Amount of the team's monthly cap used by completed, non-voided automatic top-ups.
	CapUsedThisMonthCents int64 `json:"cap_used_this_month_cents"`
	// Amount of the team's monthly cap reserved by an unresolved automatic top-up.
	CapReservedThisMonthCents int64 `json:"cap_reserved_this_month_cents"`
	// Amount of the team's monthly cap available for another automatic top-up.
	CapRemainingThisMonthCents int64 `json:"cap_remaining_this_month_cents"`

	MonthStartsAt time.Time `json:"month_starts_at"`
	MonthEndsAt   time.Time `json:"month_ends_at"`

	CanConfigure      bool `json:"can_configure"`
	CanUpdateSettings bool `json:"can_update_settings"`
	// Whether the current purchaser started a Checkout session that is still open.
	CanResumeSetup bool `json:"can_resume_setup"`
	// Whether this purchaser can clear payment configuration or cancel an outstanding setup.
	// False when only an earlier invoice remains to be settled after disablement.
	CanDisable           bool `json:"can_disable"`
	CanOpenBillingPortal bool `json:"can_open_billing_portal"`
}

// swagger:model BillingPortalResponse
type BillingPortalResponse struct {
	// Short-lived URL to the authenticated User's Stripe Billing Portal.
	// required: true
	PortalURL string `json:"portal_url"`
}

// BalanceInfo contains balance and estimated time until depletion
// swagger:model BalanceInfo
type BalanceInfo struct {
	// Available balance in US cents (100 = $1.00)
	// required: true
	// example: 50000
	AvailableBalance int64 `json:"available_balance"`

	// Estimated time when balance will be completely depleted based on current resource usage
	// required: false
	// example: 2025-05-20T10:30:00Z
	EstimatedRunoutTime time.Time `json:"estimated_runout_time"`

	// Total hourly cost of all active resources in US cents (100 = $1.00/hour).
	// Fractional cents are preserved for accurate runout estimates.
	// required: true
	// example: 1250.5
	HourlyRate float64 `json:"hourly_rate"`

	// Number of active virtual machines consuming balance
	// required: true
	// example: 2
	VirtualMachineCount int `json:"virtual_machine_count"`

	// Number of active bare metal servers consuming balance
	// required: true
	// example: 1
	BareMetalServerCount int `json:"bare_metal_server_count"`

	// Minimum balance threshold in US cents (100 = $1.00). Only included when non-zero.
	// required: false
	// example: 1000
	MinimumBalance int64 `json:"minimum_balance,omitempty"`
}
