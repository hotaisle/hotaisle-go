package api_test

import (
	"encoding/json/v2"
	"testing"

	types "github.com/hotaisle/hotaisle-go/api"
)

func TestAutomaticRebillStatusAlwaysIncludesEnablement(t *testing.T) {
	t.Parallel()
	for _, enabled := range []bool{false, true} {
		encoded, err := json.Marshal(types.AutomaticRebillStatus{
			Enabled:                    enabled,
			State:                      types.AutomaticRebillPaymentProcessing,
			CapUsedThisMonthCents:      1,
			CapReservedThisMonthCents:  2,
			CapRemainingThisMonthCents: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatal(err)
		}
		if got, present := fields["enabled"]; !present || got != enabled || fields["state"] != "payment_processing" {
			t.Fatalf("enablement must be explicit independently of settlement: %s", encoded)
		}
		if _, present := fields["minimum_balance_cents"]; present {
			t.Fatalf("automatic rebill status exposes minimum_balance_cents: %s", encoded)
		}
		for name, want := range map[string]float64{
			"cap_used_this_month_cents":      1,
			"cap_reserved_this_month_cents":  2,
			"cap_remaining_this_month_cents": 3,
		} {
			if got := fields[name]; got != want {
				t.Errorf("%s = %v, want %v", name, got, want)
			}
		}
	}
}

func TestAutomaticRebillSettingsRequestValidate(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		settings types.AutomaticRebillSettingsRequest
		wantErr  bool
	}{
		{
			name: "minimum valid settings",
			settings: types.AutomaticRebillSettingsRequest{
				ThresholdCents:    types.MinimumAutoRebillThresholdCents,
				RebillAmountCents: types.MinimumAutoRebillCents,
				MonthlyCapCents:   types.MinimumAutoRebillCents,
			},
		},
		{
			name: "negative threshold",
			settings: types.AutomaticRebillSettingsRequest{
				ThresholdCents: -1, RebillAmountCents: 2500, MonthlyCapCents: 2500,
			},
			wantErr: true,
		},
		{
			name: "zero threshold",
			settings: types.AutomaticRebillSettingsRequest{
				ThresholdCents: 0, RebillAmountCents: 2500, MonthlyCapCents: 2500,
			},
			wantErr: true,
		},
		{
			name: "cap below amount",
			settings: types.AutomaticRebillSettingsRequest{
				ThresholdCents: 1001, RebillAmountCents: 5000, MonthlyCapCents: 4999,
			},
			wantErr: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := test.settings.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestAutomaticRebillSettingsUpdateValidate(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		update  types.AutomaticRebillSettingsUpdate
		wantErr bool
	}{
		{name: "empty", update: types.AutomaticRebillSettingsUpdate{}, wantErr: true},
		{
			name:   "valid threshold only",
			update: types.AutomaticRebillSettingsUpdate{ThresholdCents: new(types.MinimumAutoRebillThresholdCents)},
		},
		{
			name:    "threshold below minimum",
			update:  types.AutomaticRebillSettingsUpdate{ThresholdCents: new(types.MinimumAutoRebillThresholdCents - 1)},
			wantErr: true,
		},
		{
			name:   "valid amount only",
			update: types.AutomaticRebillSettingsUpdate{RebillAmountCents: new(types.MinimumAutoRebillCents)},
		},
		{
			name:    "amount below minimum",
			update:  types.AutomaticRebillSettingsUpdate{RebillAmountCents: new(types.MinimumAutoRebillCents - 1)},
			wantErr: true,
		},
		{
			name:    "amount above maximum",
			update:  types.AutomaticRebillSettingsUpdate{RebillAmountCents: new(types.MaximumAutoRebillCents + 1)},
			wantErr: true,
		},
		{
			name:    "cap below minimum rebill",
			update:  types.AutomaticRebillSettingsUpdate{MonthlyCapCents: new(types.MinimumAutoRebillCents - 1)},
			wantErr: true,
		},
		{
			name: "cap below updated amount",
			update: types.AutomaticRebillSettingsUpdate{
				RebillAmountCents: new(int64(5000)),
				MonthlyCapCents:   new(int64(4999)),
			},
			wantErr: true,
		},
		{
			name: "valid combined update",
			update: types.AutomaticRebillSettingsUpdate{
				ThresholdCents:    new(int64(1000)),
				RebillAmountCents: new(int64(5000)),
				MonthlyCapCents:   new(int64(10000)),
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := test.update.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
