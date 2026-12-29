package repository

import (
	"context"
	"math"
	"testing"

	"expense-tracker/internal/database"
	"expense-tracker/internal/models"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestSummariesUsePaidAmountForPaidExpenses(t *testing.T) {
	db := newAllocationTestDB(t)
	ctx := context.Background()
	repo := NewTransactionRepository(&database.DB{DB: db})

	cycle := "2027-01"
	paid := models.StatusPaid
	paidAmt := 1572.22
	receipt := "receipt-data"
	pending := models.StatusPending
	zero := 0.0

	_, err := repo.Create(ctx, models.CreateTransactionRequest{
		Type:         models.TypeIncome,
		Category:     "เงินเดือน",
		Description:  "income",
		Amount:       49322.11,
		Date:         "2027-01-01",
		BillingCycle: &cycle,
	}, "allocation-owner", "allocation-owner", "allocation-group")
	if err != nil {
		t.Fatalf("create income: %v", err)
	}

	utilityTx, err := repo.Create(ctx, models.CreateTransactionRequest{
		Type:         models.TypeExpense,
		Category:     "ค่าน้ำ-ไฟ",
		Description:  "ค่าไฟ",
		Amount:       786.11,
		Date:         "2026-12-25",
		BillingCycle: &cycle,
		Status:       &pending,
		PaidAmount:   &zero,
	}, "allocation-owner", "allocation-owner", "allocation-group")
	if err != nil {
		t.Fatalf("create utility expense: %v", err)
	}
	_, err = repo.Update(ctx, utilityTx.ID, "allocation-group", models.UpdateTransactionRequest{
		Status:       &paid,
		PaidAmount:   &paidAmt,
		ReceiptImage: &receipt,
	})
	if err != nil {
		t.Fatalf("mark utility expense paid: %v", err)
	}

	_, err = repo.Create(ctx, models.CreateTransactionRequest{
		Type:         models.TypeExpense,
		Category:     "ค่าเช่า",
		Description:  "ที่จอดรถ",
		Amount:       2000.00,
		Date:         "2027-01-05",
		BillingCycle: &cycle,
		Status:       &pending,
		PaidAmount:   &zero,
	}, "allocation-owner", "allocation-owner", "allocation-group")
	if err != nil {
		t.Fatalf("create pending expense: %v", err)
	}

	monthly, err := repo.GetByMonthYear(ctx, 1, 2027, "allocation-group")
	if err != nil {
		t.Fatalf("GetByMonthYear: %v", err)
	}
	if !almostEqual(monthly.Summary.TotalIncome, 49322.11) ||
		!almostEqual(monthly.Summary.TotalPaid, 1572.22) ||
		!almostEqual(monthly.Summary.TotalPending, 2000.00) {
		t.Fatalf("unexpected monthly summary: %+v", monthly.Summary)
	}

	wallet, err := repo.GetWalletSummary(ctx, 1, 2027, "allocation-group")
	if err != nil {
		t.Fatalf("GetWalletSummary: %v", err)
	}
	if !almostEqual(wallet.GroupTotal.TotalExpense, 3572.22) ||
		!almostEqual(wallet.GroupTotal.TotalPaid, 1572.22) ||
		!almostEqual(wallet.GroupTotal.TotalPending, 2000.00) {
		t.Fatalf("unexpected wallet group total: %+v", wallet.GroupTotal)
	}

	annual, err := repo.GetAnnualSummary(ctx, 2027, "allocation-group")
	if err != nil {
		t.Fatalf("GetAnnualSummary: %v", err)
	}
	if !almostEqual(annual.TotalIncome, 49322.11) ||
		!almostEqual(annual.TotalExpense, 3572.22) ||
		!almostEqual(annual.NetBalance, 45749.89) {
		t.Fatalf("unexpected annual summary: income=%.2f expense=%.2f net=%.2f",
			annual.TotalIncome, annual.TotalExpense, annual.NetBalance)
	}
	if len(annual.MonthlyData) == 0 || !almostEqual(annual.MonthlyData[0].Expense, 3572.22) {
		t.Fatalf("unexpected annual Jan expense: %+v", annual.MonthlyData)
	}

	foundUtility := false
	for _, c := range annual.CategoryData {
		if c.Type == models.TypeExpense && c.Category == "ค่าน้ำ-ไฟ" {
			foundUtility = true
			if !almostEqual(c.Amount, 1572.22) {
				t.Fatalf("expected ค่าน้ำ-ไฟ category amount 1572.22, got %.2f", c.Amount)
			}
		}
	}
	if !foundUtility {
		t.Fatalf("missing EXPENSE|ค่าน้ำ-ไฟ in annual CategoryData: %+v", annual.CategoryData)
	}
}
