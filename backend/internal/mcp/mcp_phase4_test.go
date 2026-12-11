package mcp

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"expense-tracker/internal/models"
)

func callToolJSON(t *testing.T, f *testFixture, tgUserID, chatID, name string, args interface{}) (bool, map[string]interface{}) {
	t.Helper()
	_, rpc := f.callMCP(t, f.tgHeaders(tgUserID, chatID), "tools/call", map[string]interface{}{
		"name":      name,
		"arguments": args,
	})
	if rpc.Error != nil {
		t.Fatalf("tool %s returned RPC error: %+v", name, rpc.Error)
	}
	resMap := rpc.Result.(map[string]interface{})
	isErr, _ := resMap["isError"].(bool)
	if isErr {
		return true, resMap
	}
	sc, _ := resMap["structuredContent"].(map[string]interface{})
	return false, sc
}

func TestPhase4_CreditToolsAndSharingScope(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()

	// Add an EDITOR user to test ShareCredit=false scoping
	_, err := f.db.Exec(`INSERT INTO users (id, username, password_hash, role, status, telegram_user_id, telegram_username, created_at, updated_at) VALUES ('usr-editor', 'carol', 'hash', 'USER', 'ACTIVE', 'tg-carol', 'carol_tg', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.db.Exec(`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-family', 'usr-editor', 'EDITOR')`)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Create credit account as alice (OWNER)
	isErr, created := callToolJSON(t, f, "tg-alice", "-100123456", "create_credit_account", map[string]interface{}{
		"name":            "UOB TMRW",
		"type":            "CREDIT_CARD",
		"bank":            "UOB",
		"creditLimit":     50000,
		"currentBalance":  10000,
		"statementDay":    15,
		"paymentDueDay":   5,
		"minPaymentRate":  5,
		"minPaymentFloor": 500,
	})
	if isErr {
		t.Fatalf("create_credit_account failed: %v", created)
	}
	accID := created["id"].(string)

	// 2. Get credit account detail by fuzzy name
	isErr, byName := callToolJSON(t, f, "tg-alice", "-100123456", "get_credit_account_detail", map[string]interface{}{
		"accountName": "TMRW",
	})
	if isErr || byName["id"] != accID {
		t.Fatalf("get_credit_account_detail by name failed: isErr=%v resp=%v", isErr, byName)
	}

	// 3. Update statement snapshot via staged Tier-2 pending action
	stagePayload, _ := json.Marshal(map[string]interface{}{
		"accountId":           accID,
		"statementDate":       "2026-12-01",
		"statementBalance":    12500,
		"statementMinimumDue": 625,
		"statementDueDate":    "2026-12-20",
	})
	staged, err := f.mcpRepo.CreatePendingAction(ctx, f.groupID, f.ownerID, "-100123456", "update_credit_account", string(stagePayload), "Update UOB statement")
	if err != nil {
		t.Fatal(err)
	}
	isErr, execRes := callToolJSON(t, f, "tg-alice", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId": staged.ID,
	})
	if isErr || execRes["status"] != "CONFIRMED" {
		t.Fatalf("execute staged update_credit_account failed: %v", execRes)
	}

	// 4. Add credit transaction & installment -> settle_early
	isErr, afterTx := callToolJSON(t, f, "tg-alice", "-100123456", "add_credit_transaction", map[string]interface{}{
		"accountId":   accID,
		"type":        "CHARGE",
		"amount":      1200,
		"date":        "2026-12-02",
		"description": "Dining",
	})
	if isErr || afterTx["currentBalance"].(float64) != 11200 {
		t.Fatalf("add_credit_transaction failed: %v", afterTx)
	}

	isErr, inst := callToolJSON(t, f, "tg-alice", "-100123456", "manage_credit_installment", map[string]interface{}{
		"action":        "add",
		"accountId":     accID,
		"itemName":      "iPad",
		"totalAmount":   10000,
		"monthlyAmount": 1000,
		"totalTerms":    10,
		"startDate":     "2026-12-01",
	})
	if isErr {
		t.Fatalf("add installment failed: %v", inst)
	}
	instID := inst["id"].(string)

	isErr, settled := callToolJSON(t, f, "tg-alice", "-100123456", "manage_credit_installment", map[string]interface{}{
		"action":         "settle_early",
		"accountId":      accID,
		"installmentId":  instID,
		"settlementDate": "2026-12-05",
		"note":           "Paid off early",
	})
	if isErr || settled["settledEarly"] != true {
		t.Fatalf("settle_early failed: %v", settled)
	}

	// 5. Reconcile credit account
	isErr, reconciled := callToolJSON(t, f, "tg-alice", "-100123456", "reconcile_credit_account", map[string]interface{}{
		"accountId":        accID,
		"asOfDate":         "2026-12-06",
		"principalBalance": 11000,
		"interestBalance":  150,
		"feeBalance":       0,
		"note":             "Matched bank app",
	})
	if isErr || reconciled["balanceMode"] != "PRINCIPAL_SPLIT" {
		t.Fatalf("reconcile_credit_account failed: %v", reconciled)
	}

	// 6. Test ShareCredit=false scoping + update_group_settings RBAC (EDITOR rejected, OWNER allowed)
	isErr, deniedSettings := callToolJSON(t, f, "tg-carol", "-100123456", "update_group_settings", map[string]interface{}{
		"shareCredit": false,
	})
	if !isErr {
		t.Fatalf("expected EDITOR update_group_settings to fail, got: %v", deniedSettings)
	}

	isErr, updatedSettings := callToolJSON(t, f, "tg-alice", "-100123456", "update_group_settings", map[string]interface{}{
		"shareCredit": false,
		"shareLoans":  false,
	})
	if isErr || updatedSettings["shareCredit"] != false {
		t.Fatalf("OWNER update_group_settings failed: %v", updatedSettings)
	}

	isErr, carolCards := callToolJSON(t, f, "tg-carol", "-100123456", "list_credit_accounts", map[string]interface{}{})
	if isErr {
		t.Fatalf("list_credit_accounts failed: %v", carolCards)
	}
	if len(carolCards["accounts"].([]interface{})) != 0 {
		t.Fatalf("expected carol to see 0 accounts when shareCredit=false, got %v", carolCards["accounts"])
	}

	// 7. Delete credit account
	isErr, delRes := callToolJSON(t, f, "tg-alice", "-100123456", "delete_credit_account", map[string]interface{}{
		"accountId": accID,
	})
	if isErr || delRes["deleted"] != true {
		t.Fatalf("delete_credit_account failed: %v", delRes)
	}
}

func TestPhase4_LoanCategoryAndGroupTools(t *testing.T) {
	f := setupTestFixture(t)

	// 1. Create loan, add entry, get detail, update, delete entry, delete loan
	isErr, createdLoan := callToolJSON(t, f, "tg-alice", "-100123456", "create_loan", map[string]interface{}{
		"type":              "BORROW",
		"name":              "Home Reno",
		"counterparty":      "KBank",
		"principal":         100000,
		"installmentAmount": 5000,
		"paymentDay":        10,
		"startDate":         "2026-12-01",
	})
	if isErr {
		t.Fatalf("create_loan failed: %v", createdLoan)
	}
	loanID := createdLoan["id"].(string)

	isErr, afterEntry := callToolJSON(t, f, "tg-alice", "-100123456", "add_loan_entry", map[string]interface{}{
		"loanId":      loanID,
		"entryType":   "INSTALLMENT",
		"amount":      5000,
		"date":        "2026-12-10",
		"description": "Installment 1",
	})
	if isErr || afterEntry["outstanding"].(float64) != 95000 {
		t.Fatalf("add_loan_entry failed: %v", afterEntry)
	}
	entries := afterEntry["entries"].([]interface{})
	entryID := entries[0].(map[string]interface{})["id"].(string)

	isErr, detail := callToolJSON(t, f, "tg-alice", "-100123456", "get_loan_detail", map[string]interface{}{
		"loanName": "Home",
	})
	if isErr || detail["id"] != loanID {
		t.Fatalf("get_loan_detail failed: %v", detail)
	}

	isErr, updatedLoan := callToolJSON(t, f, "tg-alice", "-100123456", "update_loan", map[string]interface{}{
		"loanId": loanID,
		"notes":  "Verified via MCP",
	})
	if isErr || updatedLoan["notes"] != "Verified via MCP" {
		t.Fatalf("update_loan failed: %v", updatedLoan)
	}

	isErr, afterDelEntry := callToolJSON(t, f, "tg-alice", "-100123456", "delete_loan_entry", map[string]interface{}{
		"loanId":  loanID,
		"entryId": entryID,
	})
	if isErr || afterDelEntry["outstanding"].(float64) != 100000 {
		t.Fatalf("delete_loan_entry failed: %v", afterDelEntry)
	}

	isErr, delLoan := callToolJSON(t, f, "tg-alice", "-100123456", "delete_loan", map[string]interface{}{
		"loanId": loanID,
	})
	if isErr || delLoan["deleted"] != true {
		t.Fatalf("delete_loan failed: %v", delLoan)
	}

	// 2. Category create -> rename -> block delete when in use -> delete unused
	isErr, cat := callToolJSON(t, f, "tg-alice", "-100123456", "manage_categories", map[string]interface{}{
		"action": "create",
		"name":   "Pet Care",
		"type":   "EXPENSE",
	})
	if isErr {
		t.Fatalf("create category failed: %v", cat)
	}
	catID := cat["id"].(string)

	isErr, catRenamed := callToolJSON(t, f, "tg-alice", "-100123456", "manage_categories", map[string]interface{}{
		"action":     "rename",
		"categoryId": catID,
		"name":       "Pets",
	})
	if isErr || catRenamed["name"] != "Pets" {
		t.Fatalf("rename category failed: %v", catRenamed)
	}

	isErr, txCreated := callToolJSON(t, f, "tg-alice", "-100123456", "create_transaction", map[string]interface{}{
		"type":        "EXPENSE",
		"category":    "Pets",
		"description": "Cat food",
		"amount":      350,
		"date":        "2026-12-05",
	})
	if isErr {
		t.Fatalf("create_transaction failed: %v", txCreated)
	}

	// Must block deleting in-use category
	isErr, _ = callToolJSON(t, f, "tg-alice", "-100123456", "manage_categories", map[string]interface{}{
		"action":     "delete",
		"categoryId": catID,
	})
	if !isErr {
		t.Fatalf("expected deleting in-use category to fail")
	}

	// 3. Group info & activity feed
	isErr, grpInfo := callToolJSON(t, f, "tg-alice", "-100123456", "get_group_info", map[string]interface{}{})
	if isErr || grpInfo["name"] != "Family Group" {
		t.Fatalf("get_group_info failed: %v", grpInfo)
	}

	isErr, feed := callToolJSON(t, f, "tg-alice", "-100123456", "get_activity_feed", map[string]interface{}{"limit": 10})
	if isErr || int(feed["count"].(float64)) == 0 {
		t.Fatalf("get_activity_feed failed: %v", feed)
	}
}

func TestPhase5_DailyDigestAndCron(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()

	// Seed a high-utilization credit card due on Dec 13, 2026
	stmtDay := 1
	dueDay := 13
	stmtDate := "2026-12-01"
	stmtBal := 8200.0
	stmtMin := 820.0
	stmtDue := "2026-12-13"
	acc := models.CreditAccount{
		Name:                "KTC Platinum",
		Type:                models.CreditAccountCreditCard,
		Bank:                "KTC",
		CreditLimit:         10000,
		CurrentBalance:      8200, // 82% utilization!
		StatementDay:        &stmtDay,
		PaymentDueDay:       &dueDay,
		StatementDate:       &stmtDate,
		StatementBalance:    &stmtBal,
		StatementMinimumDue: &stmtMin,
		StatementDueDate:    &stmtDue,
		MinPaymentRate:      10,
		MinPaymentFloor:     500,
	}
	if err := f.creditRepo.CreateAccount(ctx, &acc, f.ownerID, f.groupID); err != nil {
		t.Fatal(err)
	}

	// Seed a borrow loan due on Dec 12, 2026
	loanPayDay := 12
	instAmt := 3000.0
	loan := &models.Loan{
		Type:              models.LoanBorrow,
		Name:              "Car Loan",
		Counterparty:      "CIMB",
		Principal:         60000,
		InstallmentAmount: &instAmt,
		PaymentDay:        &loanPayDay,
		StartDate:         "2026-01-01",
	}
	if err := f.loanRepo.Create(ctx, loan, f.ownerID, f.groupID); err != nil {
		t.Fatal(err)
	}

	// 1. Check MCP tool on Friday 2026-12-11 (due within 3 days!)
	isErr, digestMap := callToolJSON(t, f, "tg-alice", "-100123456", "get_upcoming_dues_digest", map[string]interface{}{
		"daysAhead": 3,
		"refDate":   "2026-12-11",
	})
	if isErr {
		t.Fatalf("get_upcoming_dues_digest failed: %v", digestMap)
	}
	if digestMap["hasActionableItems"] != true {
		t.Fatalf("expected hasActionableItems=true, got %v", digestMap)
	}
	if len(digestMap["upcomingCreditDues"].([]interface{})) != 1 {
		t.Fatalf("expected 1 upcoming credit due, got %v", digestMap["upcomingCreditDues"])
	}
	if len(digestMap["upcomingLoanDues"].([]interface{})) != 1 {
		t.Fatalf("expected 1 upcoming loan due, got %v", digestMap["upcomingLoanDues"])
	}
	if len(digestMap["highUtilizationCards"].([]interface{})) != 1 {
		t.Fatalf("expected 1 high utilization alert, got %v", digestMap["highUtilizationCards"])
	}

	// 2. RunDailyDigestCron dry-run on Sunday 2026-12-13
	cronRes, err := f.ops.RunDailyDigestCron(ctx, "", time.Date(2026, 12, 13, 8, 0, 0, 0, bangkokLoc), true)
	if err != nil {
		t.Fatalf("RunDailyDigestCron failed: %v", err)
	}
	if !cronRes.IsSunday || cronRes.GroupsChecked != 1 {
		t.Fatalf("unexpected cron result: %+v", cronRes)
	}
	msg := FormatDigestTelegramMessage(&cronRes.Results[0])
	if msg == "" {
		t.Fatal("expected non-empty formatted digest message")
	}
}
