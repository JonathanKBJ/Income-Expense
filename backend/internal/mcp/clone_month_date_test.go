package mcp

import (
	"context"
	"testing"

	"expense-tracker/internal/models"
)

func TestShiftDateByMonths(t *testing.T) {
	cases := []struct {
		name          string
		date          string
		monthDiff     int
		fallbackYear  int
		fallbackMonth int
		want          string
	}{
		{"prior month cutoff shifts forward one month", "2026-11-25", 1, 2027, 1, "2026-12-25"},
		{"in-cycle date shifts across year boundary", "2026-12-03", 1, 2027, 1, "2027-01-03"},
		{"month-end clamps in non-leap February", "2027-01-30", 1, 2027, 2, "2027-02-28"},
		{"month-end clamps in leap February", "2024-01-31", 1, 2024, 2, "2024-02-29"},
		{"multi-month forward shift preserves offset", "2026-11-25", 3, 2027, 3, "2027-02-25"},
		{"backward shift across year boundary", "2027-01-15", -1, 2026, 12, "2026-12-15"},
		{"invalid date falls back to target month first", "not-a-date", 1, 2027, 1, "2027-01-01"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := shiftDateByMonths(tc.date, tc.monthDiff, tc.fallbackYear, tc.fallbackMonth)
			if got != tc.want {
				t.Fatalf("shiftDateByMonths(%q, %d) = %q, want %q", tc.date, tc.monthDiff, got, tc.want)
			}
		})
	}
}

func TestCloneMonthPreservesBillingCycleDateOffset(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()
	actor := &models.ActorContext{UserID: f.ownerID, GroupID: f.groupID, GroupRole: models.RoleOwner, Source: "jwt"}

	cycleDec := "2026-12"
	pending := models.StatusPending
	zero := 0.0

	for _, item := range []struct {
		desc string
		date string
		amt  float64
	}{
		{"เงินเดือน", "2026-11-25", 20650},
		{"ค่าไฟ", "2026-11-30", 1500},
		{"ค่าบ้าน", "2026-12-03", 2750},
	} {
		_, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
			Type:         models.TypeExpense,
			Category:     "ทั่วไป",
			Description:  item.desc,
			Amount:       item.amt,
			Date:         item.date,
			BillingCycle: &cycleDec,
			Status:       &pending,
			PaidAmount:   &zero,
		}, f.ownerID, f.ownerID, f.groupID)
		if err != nil {
			t.Fatalf("seed %s: %v", item.desc, err)
		}
	}

	// Clone 2026-12 -> 2027-01
	_, err := f.ops.CloneMonth(ctx, actor, models.CloneMonthRequest{
		SourceMonth: 12,
		SourceYear:  2026,
		TargetMonth: 1,
		TargetYear:  2027,
	})
	if err != nil {
		t.Fatalf("CloneMonth 2026-12 -> 2027-01 failed: %v", err)
	}

	janRes, err := f.txRepo.GetByMonthYear(ctx, 1, 2027, f.groupID)
	if err != nil {
		t.Fatalf("GetByMonthYear 2027-01: %v", err)
	}
	wantJan := map[string]string{
		"เงินเดือน": "2026-12-25",
		"ค่าไฟ":     "2026-12-30",
		"ค่าบ้าน":   "2027-01-03",
	}
	if len(janRes.Transactions) != len(wantJan) {
		t.Fatalf("expected %d Jan transactions, got %d", len(wantJan), len(janRes.Transactions))
	}
	for _, tx := range janRes.Transactions {
		if want, ok := wantJan[tx.Description]; !ok || tx.Date != want {
			t.Fatalf("Jan tx %q got date %s, want %s", tx.Description, tx.Date, want)
		}
		if tx.BillingCycle == nil || *tx.BillingCycle != "2027-01" {
			t.Fatalf("Jan tx %q got billingCycle %v, want 2027-01", tx.Description, tx.BillingCycle)
		}
	}

	// Add a Jan 30 transaction in cycle 2027-01, then clone 2027-01 -> 2027-02
	cycleJan := "2027-01"
	_, err = f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:         models.TypeExpense,
		Category:     "ทั่วไป",
		Description:  "ค่าโทรสิ้นเดือน",
		Amount:       1929,
		Date:         "2027-01-30",
		BillingCycle: &cycleJan,
		Status:       &pending,
		PaidAmount:   &zero,
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatalf("seed Jan 30 tx: %v", err)
	}

	_, err = f.ops.CloneMonth(ctx, actor, models.CloneMonthRequest{
		SourceMonth: 1,
		SourceYear:  2027,
		TargetMonth: 2,
		TargetYear:  2027,
	})
	if err != nil {
		t.Fatalf("CloneMonth 2027-01 -> 2027-02 failed: %v", err)
	}

	febRes, err := f.txRepo.GetByMonthYear(ctx, 2, 2027, f.groupID)
	if err != nil {
		t.Fatalf("GetByMonthYear 2027-02: %v", err)
	}
	wantFeb := map[string]string{
		"เงินเดือน":      "2027-01-25",
		"ค่าไฟ":          "2027-01-30",
		"ค่าบ้าน":        "2027-02-03",
		"ค่าโทรสิ้นเดือน": "2027-02-28",
	}
	if len(febRes.Transactions) != len(wantFeb) {
		t.Fatalf("expected %d Feb transactions, got %d", len(wantFeb), len(febRes.Transactions))
	}
	for _, tx := range febRes.Transactions {
		if want, ok := wantFeb[tx.Description]; !ok || tx.Date != want {
			t.Fatalf("Feb tx %q got date %s, want %s", tx.Description, tx.Date, want)
		}
		if tx.BillingCycle == nil || *tx.BillingCycle != "2027-02" {
			t.Fatalf("Feb tx %q got billingCycle %v, want 2027-02", tx.Description, tx.BillingCycle)
		}
	}
}
