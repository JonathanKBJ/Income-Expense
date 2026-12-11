package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"expense-tracker/internal/database"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"

	_ "modernc.org/sqlite"
)

type testFixture struct {
	db         *database.DB
	mcpRepo    *repository.MCPRepository
	txRepo     *repository.TransactionRepository
	catRepo    *repository.CategoryRepository
	groupRepo  *repository.GroupRepository
	creditRepo *repository.CreditRepository
	loanRepo   *repository.LoanRepository
	ops        *OpsService
	server     *Server
	groupID    string
	otherGroup string
	ownerID    string
	viewerID   string
	botSecret  string
}

func setupTestFixture(t *testing.T) *testFixture {
	t.Helper()
	dbPath := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "mcp_test.db"))
	db, err := database.New(dbPath)
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate db: %v", err)
	}

	groupID := "grp-family"
	otherGroup := "grp-other"
	ownerID := "usr-owner"
	viewerID := "usr-viewer"

	stmts := []string{
		`INSERT INTO groups (id, name, telegram_chat_id, created_at) VALUES ('grp-family', 'Family Group', '-100123456', '2026-11-01T00:00:00Z')`,
		`INSERT INTO groups (id, name, created_at) VALUES ('grp-other', 'Other Group', '2026-11-01T00:00:00Z')`,
		`INSERT INTO users (id, username, password_hash, role, status, telegram_user_id, telegram_username, created_at, updated_at) VALUES ('usr-owner', 'alice', 'hash', 'USER', 'ACTIVE', 'tg-alice', 'alice_tg', '2026-11-01T00:00:00Z', '2026-11-01T00:00:00Z')`,
		`INSERT INTO users (id, username, password_hash, role, status, telegram_user_id, telegram_username, created_at, updated_at) VALUES ('usr-viewer', 'bob', 'hash', 'USER', 'ACTIVE', 'tg-bob', 'bob_tg', '2026-11-01T00:00:00Z', '2026-11-01T00:00:00Z')`,
		`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-family', 'usr-owner', 'OWNER')`,
		`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-family', 'usr-viewer', 'VIEWER')`,
		`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-other', 'usr-owner', 'OWNER')`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("seed failed (%s): %v", s, err)
		}
	}

	txRepo := repository.NewTransactionRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	groupRepo := repository.NewGroupRepository(db.DB)
	creditRepo := repository.NewCreditRepository(db.DB)
	loanRepo := repository.NewLoanRepository(db.DB)
	telegramRepo := repository.NewTelegramRepository(db.DB)
	mcpRepo := repository.NewMCPRepository(db.DB)
	activityRepo := repository.NewActivityLogRepository(db.DB)

	botSecret := "super-secret"
	ops := NewOpsService(txRepo, catRepo, groupRepo, creditRepo, loanRepo, telegramRepo, mcpRepo, activityRepo)
	auth := NewAuthenticator(mcpRepo, nil, botSecret)
	srv := NewServer(auth, ops)

	return &testFixture{
		db:         db,
		mcpRepo:    mcpRepo,
		txRepo:     txRepo,
		catRepo:    catRepo,
		groupRepo:  groupRepo,
		creditRepo: creditRepo,
		loanRepo:   loanRepo,
		ops:        ops,
		server:     srv,
		groupID:    groupID,
		otherGroup: otherGroup,
		ownerID:    ownerID,
		viewerID:   viewerID,
		botSecret:  botSecret,
	}
}

func (f *testFixture) callMCP(t *testing.T, headers map[string]string, method string, params interface{}) (*httptest.ResponseRecorder, RPCResponse) {
	t.Helper()
	rawParams, _ := json.Marshal(params)
	bodyBytes, _ := json.Marshal(RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("1"),
		Method:  method,
		Params:  rawParams,
	})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(bodyBytes))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.server.ServeHTTP(rec, req)
	var rpc RPCResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &rpc)
	return rec, rpc
}

func (f *testFixture) tgHeaders(tgUserID, chatID string) map[string]string {
	return map[string]string{
		"Content-Type":          "application/json",
		"X-Telegram-Bot-Secret": f.botSecret,
		"X-Telegram-User-Id":    tgUserID,
		"X-Telegram-Chat-Id":    chatID,
	}
}

func TestMCPProtocol_InitializeToolsAndRBAC(t *testing.T) {
	f := setupTestFixture(t)

	// 1. Unauthenticated request returns 401
	rec, _ := f.callMCP(t, map[string]string{"Content-Type": "application/json"}, "initialize", map[string]interface{}{})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /mcp, got %d", rec.Code)
	}

	// 2. Initialize succeeds for linked Telegram user
	rec, rpc := f.callMCP(t, f.tgHeaders("tg-alice", "-100123456"), "initialize", map[string]interface{}{})
	if rec.Code != http.StatusOK || rpc.Error != nil {
		t.Fatalf("initialize failed: code=%d err=%v", rec.Code, rpc.Error)
	}

	// 3. tools/list returns registered tools
	rec, rpc = f.callMCP(t, f.tgHeaders("tg-alice", "-100123456"), "tools/list", map[string]interface{}{})
	if rec.Code != http.StatusOK || rpc.Error != nil {
		t.Fatalf("tools/list failed: %v", rpc.Error)
	}
	resMap := rpc.Result.(map[string]interface{})
	tools := resMap["tools"].([]interface{})
	if len(tools) < 18 {
		t.Fatalf("expected at least 18 MCP tools, got %d", len(tools))
	}

	// 4. VIEWER can read, but cannot write
	_, rpcViewerRead := f.callMCP(t, f.tgHeaders("tg-bob", "-100123456"), "tools/call", map[string]interface{}{
		"name":      "list_transactions",
		"arguments": map[string]interface{}{"month": 12, "year": 2026},
	})
	readMap := rpcViewerRead.Result.(map[string]interface{})
	if readMap["isError"] == true {
		t.Fatalf("expected VIEWER read to succeed, got error: %v", readMap)
	}

	_, rpcViewerWrite := f.callMCP(t, f.tgHeaders("tg-bob", "-100123456"), "tools/call", map[string]interface{}{
		"name": "create_transaction",
		"arguments": map[string]interface{}{
			"type": "EXPENSE", "category": "Utilities", "description": "Water", "amount": 200,
		},
	})
	writeMap := rpcViewerWrite.Result.(map[string]interface{})
	if writeMap["isError"] != true {
		t.Fatalf("expected VIEWER write to be denied, got: %v", writeMap)
	}

	// 5. PAT authentication & revocation
	patRes, err := f.mcpRepo.CreatePAT(context.Background(), f.ownerID, f.groupID, "ChatGPT Business", "read,write")
	if err != nil {
		t.Fatalf("CreatePAT failed: %v", err)
	}
	if !strings.HasPrefix(patRes.Token, "ie_mcp_") {
		t.Fatalf("expected ie_mcp_ token prefix, got %q", patRes.Token)
	}
	patHeaders := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + patRes.Token,
	}
	recPat, rpcPat := f.callMCP(t, patHeaders, "ping", map[string]interface{}{})
	if recPat.Code != http.StatusOK || rpcPat.Error != nil {
		t.Fatalf("PAT ping failed: code=%d err=%v", recPat.Code, rpcPat.Error)
	}

	if err := f.mcpRepo.RevokePAT(context.Background(), patRes.TokenInfo.ID, f.ownerID, f.groupID); err != nil {
		t.Fatalf("RevokePAT failed: %v", err)
	}
	recRevoked, _ := f.callMCP(t, patHeaders, "ping", map[string]interface{}{})
	if recRevoked.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after PAT revocation, got %d", recRevoked.Code)
	}
}

func TestCloneMonthAndBatchUpdate_WithDryRunSyncAndAnomalies(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()

	// Seed a credit card with balance 5000 (min payment 5% = 250 -> floor 500)
	acc := models.CreditAccount{
		Name:            "UOB TMRW",
		Type:            models.CreditAccountCreditCard,
		Bank:            "UOB",
		CreditLimit:     50000,
		CurrentBalance:  12000, // 5% = 600
		MinPaymentRate:  5,
		MinPaymentFloor: 500,
	}
	if err := f.creditRepo.CreateAccount(ctx, &acc, f.ownerID, f.groupID); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// Seed Jan 2026 transactions (including Jan 31 date clamping test)
	stPaid := models.StatusPaid
	paid := 1500.0
	rcpt := "data:image/jpeg;base64,abc"
	_, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:        models.TypeIncome,
		Category:    "Salary",
		Description: "เงินเดือน",
		Amount:      45000,
		Date:        "2026-01-31",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:         models.TypeExpense,
		Category:     "Utilities",
		Description:  "ค่าไฟ",
		Amount:       1500,
		Date:         "2026-01-31",
		Status:       &stPaid,
		PaidAmount:   &paid,
		ReceiptImage: &rcpt,
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:            models.TypeExpense,
		Category:        "Credit Card",
		Description:     "บัตร UOB TMRW",
		Amount:          300, // stale amount; should sync to 600
		Date:            "2026-01-25",
		CreditAccountID: &acc.ID,
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	actor := &models.ActorContext{UserID: f.ownerID, GroupID: f.groupID, GroupRole: models.RoleOwner, Source: "telegram"}

	// 1. Dry-run clone Jan -> Feb 2026 with AutoSyncCreditDues
	preview, err := f.ops.CloneMonth(ctx, actor, models.CloneMonthRequest{
		SourceMonth:        1,
		SourceYear:         2026,
		TargetMonth:        2,
		TargetYear:         2026,
		AutoSyncCreditDues: true,
		DryRun:             true,
	})
	if err != nil {
		t.Fatalf("CloneMonth dryRun failed: %v", err)
	}
	if preview.ClonedCount != 3 || preview.SyncedCreditCount != 1 {
		t.Fatalf("unexpected clone preview counts: %+v", preview)
	}
	// Ensure DB still has 0 items for Feb 2026
	febCheck, _ := f.txRepo.GetByMonthYear(ctx, 2, 2026, f.groupID)
	if len(febCheck.Transactions) != 0 {
		t.Fatalf("expected 0 Feb transactions after dryRun, got %d", len(febCheck.Transactions))
	}

	// 2. Execute clone Jan -> Feb 2026
	executed, err := f.ops.CloneMonth(ctx, actor, models.CloneMonthRequest{
		SourceMonth:        1,
		SourceYear:         2026,
		TargetMonth:        2,
		TargetYear:         2026,
		AutoSyncCreditDues: true,
		DryRun:             false,
	})
	if err != nil {
		t.Fatalf("CloneMonth execute failed: %v", err)
	}
	if executed.ClonedCount != 3 {
		t.Fatalf("expected 3 cloned, got %d", executed.ClonedCount)
	}

	febRes, _ := f.txRepo.GetByMonthYear(ctx, 2, 2026, f.groupID)
	if len(febRes.Transactions) != 3 {
		t.Fatalf("expected 3 Feb transactions, got %d", len(febRes.Transactions))
	}
	for _, tx := range febRes.Transactions {
		if tx.Description == "ค่าไฟ" {
			if tx.Date != "2026-02-28" {
				t.Fatalf("expected Jan 31 to clamp to 2026-02-28, got %s", tx.Date)
			}
			if tx.Status == nil || *tx.Status != models.StatusPending {
				t.Fatalf("expected cloned expense to reset to PENDING")
			}
		}
		if tx.Description == "บัตร UOB TMRW" && tx.Amount != 600 {
			t.Fatalf("expected auto-synced credit amount 600, got %.2f", tx.Amount)
		}
	}

	// 3. Re-running clone skips duplicates
	dupRun, err := f.ops.CloneMonth(ctx, actor, models.CloneMonthRequest{
		SourceMonth:        1,
		SourceYear:         2026,
		TargetMonth:        2,
		TargetYear:         2026,
		AutoSyncCreditDues: true,
		DryRun:             false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if dupRun.ClonedCount != 0 || dupRun.SkippedDuplicates != 3 {
		t.Fatalf("expected 0 cloned and 3 skipped duplicates, got %+v", dupRun)
	}

	// 4. BatchUpdate dry-run with anomaly check (1500 -> 18000 is 12x!) + delete
	salAmt := 48500.0
	elecAmt := 18000.0
	batchPreview, err := f.ops.BatchUpdateTransactions(ctx, actor, models.BatchUpdateTransactionsRequest{
		Month:  2,
		Year:   2026,
		DryRun: true,
		Updates: []models.BatchUpdateTransactionItem{
			{MatchDescription: "เงินเดือน", Amount: &salAmt},
			{MatchDescription: "ค่าไฟ", Amount: &elecAmt},
			{MatchDescription: "UOB", Delete: true},
		},
	})
	if err != nil {
		t.Fatalf("BatchUpdate dryRun failed: %v", err)
	}
	if batchPreview.UpdatedCount != 2 || batchPreview.DeletedCount != 1 {
		t.Fatalf("unexpected batch preview counts: %+v", batchPreview)
	}
	if len(batchPreview.Warnings) != 1 {
		t.Fatalf("expected 1 anomaly warning for 12x electricity jump, got %v", batchPreview.Warnings)
	}

	// 5. Execute real batch update via Stage -> Execute Pending Action
	payloadBytes, _ := json.Marshal(models.BatchUpdateTransactionsRequest{
		Month:  2,
		Year:   2026,
		DryRun: false,
		Updates: []models.BatchUpdateTransactionItem{
			{MatchDescription: "เงินเดือน", Amount: &salAmt},
		},
	})
	staged, err := f.mcpRepo.CreatePendingAction(ctx, f.groupID, f.ownerID, "-100123456", "batch_update_transactions", string(payloadBytes), "Update Salary")
	if err != nil {
		t.Fatal(err)
	}

	// Different group actor cannot execute this pending action
	otherPAT, err := f.mcpRepo.CreatePAT(ctx, f.ownerID, f.otherGroup, "OtherGroupPAT", "read,write")
	if err != nil {
		t.Fatalf("CreatePAT failed: %v", err)
	}
	_, rpcWrongGrp := f.callMCP(t, map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + otherPAT.Token,
	}, "tools/call", map[string]interface{}{
		"name":      "execute_pending_action",
		"arguments": map[string]interface{}{"actionId": staged.ID},
	})
	if rpcWrongGrp.Result.(map[string]interface{})["isError"] != true {
		t.Fatalf("expected cross-group execute_pending_action to fail, got: %v", rpcWrongGrp.Result)
	}

	// Execute valid confirmation
	_, rpcExec := f.callMCP(t, f.tgHeaders("tg-alice", "-100123456"), "tools/call", map[string]interface{}{
		"name":      "execute_pending_action",
		"arguments": map[string]interface{}{"actionId": staged.ID},
	})
	execRes := rpcExec.Result.(map[string]interface{})
	if execRes["isError"] == true {
		t.Fatalf("execute_pending_action failed: %v", execRes)
	}

	// Double execution must fail
	_, rpcExec2 := f.callMCP(t, f.tgHeaders("tg-alice", "-100123456"), "tools/call", map[string]interface{}{
		"name":      "execute_pending_action",
		"arguments": map[string]interface{}{"actionId": staged.ID},
	})
	if rpcExec2.Result.(map[string]interface{})["isError"] != true {
		t.Fatalf("expected double execution to fail")
	}

	febAfter, _ := f.txRepo.GetByMonthYear(ctx, 2, 2026, f.groupID)
	for _, tx := range febAfter.Transactions {
		if tx.Description == "เงินเดือน" && tx.Amount != 48500 {
			t.Fatalf("expected updated salary 48500, got %.2f", tx.Amount)
		}
	}
}

func TestSmartSlipMatching_AliasLearningSubsetSumAndTwoWaySync(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()
	actor := &models.ActorContext{UserID: f.ownerID, GroupID: f.groupID, GroupRole: models.RoleOwner, Source: "telegram"}

	// Create borrow loan & link a bill to verify two-way sync
	instAmt := 2000.0
	loan := &models.Loan{
		Type:              models.LoanBorrow,
		Name:              "รถจักรยานยนต์",
		Counterparty:      "Krungsri Auto",
		Principal:         24000,
		InstallmentAmount: &instAmt,
		StartDate:         "2026-01-01",
	}
	if err := f.loanRepo.Create(ctx, loan, f.ownerID, f.groupID); err != nil {
		t.Fatal(err)
	}

	billRent, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:        models.TypeExpense,
		Category:    "Housing",
		Description: "ค่าเช่าห้อง",
		Amount:      5000,
		Date:        "2026-12-05",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	billElec, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:        models.TypeExpense,
		Category:    "Utilities",
		Description: "ค่าไฟ",
		Amount:      1500,
		Date:        "2026-12-05",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	billBike, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:        models.TypeExpense,
		Category:    "Transportation",
		Description: "ค่างวดรถ",
		Amount:      2000,
		Date:        "2026-12-06",
		LoanID:      &loan.ID,
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Fuzzy match: slip 1542 THB to MEA (diff +42 from ค่าไฟ 1500)
	elecMatch, err := f.ops.MatchSlipCandidates(ctx, actor, models.MatchSlipRequest{
		Amount:        1542,
		RecipientName: "การไฟฟ้านครหลวง MEA",
		Date:          "2026-12-05",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(elecMatch.Candidates) == 0 || elecMatch.Candidates[0].TransactionID != billElec.ID {
		t.Fatalf("expected ค่าไฟ to rank #1 for 1542 MEA slip, got: %+v", elecMatch.Candidates)
	}

	// 2. Multi-bill subset-sum: slip 3500 THB = ค่าไฟ (1500) + ค่างวดรถ (2000)
	comboMatch, err := f.ops.MatchSlipCandidates(ctx, actor, models.MatchSlipRequest{
		Amount: 3500,
		Date:   "2026-12-06",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(comboMatch.MultiBillCandidates) == 0 {
		t.Fatalf("expected multi-bill subset-sum combo candidate for 3500 = 1500+2000")
	}

	// 3. Pay billRent with payee "นายสมชาย ใจดี" (teaches alias) & test refNo dedup
	_, err = f.ops.PayPendingBillWithSync(ctx, actor, models.TelegramPayBillRequest{
		TransactionID: billRent.ID,
		PaidAmount:    5000,
		ReceiptImage:  "data:image/jpeg;base64,rentslip",
		PayeeName:     "นายสมชาย ใจดี",
		BankName:      "KBANK",
		SlipRefNo:     "REF-20261205-001",
	})
	if err != nil {
		t.Fatalf("PayPendingBillWithSync (rent) failed: %v", err)
	}

	// Duplicate refNo check
	dupCheck, err := f.ops.MatchSlipCandidates(ctx, actor, models.MatchSlipRequest{
		Amount: 5000,
		RefNo:  "REF-20261205-001",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !dupCheck.IsDuplicateSlip || dupCheck.DuplicateTransactionID != billRent.ID {
		t.Fatalf("expected duplicate slip warning for REF-20261205-001, got %+v", dupCheck)
	}

	// Next month's rent bill with DIFFERENT amount (5350 vs 5000) still matches "นาย สมชาย ใจดี" via learned alias!
	billRentJan, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type:        models.TypeExpense,
		Category:    "Housing",
		Description: "ค่าเช่าห้อง",
		Amount:      5350,
		Date:        "2027-01-05",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	aliasMatch, err := f.ops.MatchSlipCandidates(ctx, actor, models.MatchSlipRequest{
		Amount:        5580, // differs by 230 from 5350!
		RecipientName: "นาย สมชาย ใจดี",
		Date:          "2027-01-05",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(aliasMatch.Candidates) == 0 || aliasMatch.Candidates[0].TransactionID != billRentJan.ID || aliasMatch.Candidates[0].Confidence != "HIGH" {
		t.Fatalf("expected learned alias HIGH confidence match on new month rent, got: %+v", aliasMatch.Candidates)
	}

	// 4. Pay billBike and verify two-way sync creates LoanEntry + adjusts billed amount when adjustAmountToPaid=true
	paidBike, err := f.ops.PayPendingBillWithSync(ctx, actor, models.TelegramPayBillRequest{
		TransactionID:      billBike.ID,
		PaidAmount:         2150,
		AdjustAmountToPaid: true,
		ReceiptImage:       "data:image/jpeg;base64,bikeslip",
	})
	if err != nil {
		t.Fatalf("PayPendingBillWithSync (bike) failed: %v", err)
	}
	if paidBike.Amount != 2150 {
		t.Fatalf("expected adjusted bill amount 2150, got %.2f", paidBike.Amount)
	}
	entries, err := f.loanRepo.ListEntries(ctx, loan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Amount != 2150 {
		t.Fatalf("expected 1 two-way synced loan entry of 2150, got %+v", entries)
	}
}

func TestAuditHardening_FailClosedSecretScopesOwnershipAndMultiBillReceipt(t *testing.T) {
	f := setupTestFixture(t)
	ctx := context.Background()

	// Add an EDITOR member (carol)
	if _, err := f.db.Exec(`INSERT INTO users (id, username, password_hash, role, status, telegram_user_id, telegram_username, created_at, updated_at) VALUES ('usr-carol', 'carol', 'hash', 'USER', 'ACTIVE', 'tg-carol', 'carol_tg', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-family', 'usr-carol', 'EDITOR')`); err != nil {
		t.Fatal(err)
	}

	// 1. Empty botSecret must fail closed (401)
	emptySecretAuth := NewAuthenticator(f.mcpRepo, nil, "")
	emptySecretServer := NewServer(emptySecretAuth, f.ops)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Telegram-User-Id", "tg-alice")
	rec := httptest.NewRecorder()
	emptySecretServer.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when botSecret is empty, got %d", rec.Code)
	}

	// 2. Read-only PAT ("read") allows read tools and denies write tools
	roPat, err := f.mcpRepo.CreatePAT(ctx, f.ownerID, f.groupID, "ReadOnly", "read")
	if err != nil {
		t.Fatal(err)
	}
	roHeaders := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + roPat.Token,
	}
	_, rpcRead := f.callMCP(t, roHeaders, "tools/call", map[string]interface{}{
		"name":      "list_transactions",
		"arguments": map[string]interface{}{"month": 12, "year": 2026},
	})
	if rpcRead.Result.(map[string]interface{})["isError"] == true {
		t.Fatalf("expected read-only PAT to succeed on list_transactions, got %v", rpcRead.Result)
	}
	_, rpcWrite := f.callMCP(t, roHeaders, "tools/call", map[string]interface{}{
		"name": "create_transaction",
		"arguments": map[string]interface{}{
			"type": "EXPENSE", "category": "Utilities", "description": "Water", "amount": 200,
		},
	})
	if rpcWrite.Result.(map[string]interface{})["isError"] != true {
		t.Fatalf("expected read-only PAT to be blocked on write tool, got %v", rpcWrite.Result)
	}

	// 3. Staged action ownership + atomic revert on failure
	b1, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type: models.TypeExpense, Category: "Utilities", Description: "Water", Amount: 300, Date: "2026-12-05",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type: models.TypeExpense, Category: "Utilities", Description: "Internet", Amount: 700, Date: "2026-12-05",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	// Carol stages an action; another non-owner EDITOR (dave) cannot confirm or cancel it, while alice (OWNER) can
	if _, err := f.db.Exec(`INSERT INTO users (id, username, password_hash, role, status, telegram_user_id, telegram_username, created_at, updated_at) VALUES ('usr-dave', 'dave', 'hash', 'USER', 'ACTIVE', 'tg-dave', 'dave_tg', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO group_members (group_id, user_id, role) VALUES ('grp-family', 'usr-dave', 'EDITOR')`); err != nil {
		t.Fatal(err)
	}

	payloadJSON, _ := json.Marshal(map[string]interface{}{
		"transactionIds": []string{b1.ID, b2.ID},
		"slipRefNo":      "COMBO-REF-99",
	})
	staged, err := f.mcpRepo.CreatePendingAction(ctx, f.groupID, "usr-carol", "-100123456", "pay_multi_bills", string(payloadJSON), "Pay Water + Internet")
	if err != nil {
		t.Fatal(err)
	}

	// Dave (another EDITOR) cannot cancel or confirm Carol's action
	isErr, _ := callToolJSON(t, f, "tg-dave", "-100123456", "cancel_pending_action", map[string]interface{}{"actionId": staged.ID})
	if !isErr {
		t.Fatalf("expected non-owner EDITOR dave to be denied cancelling carol's action")
	}
	isErr, _ = callToolJSON(t, f, "tg-dave", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId": staged.ID, "receiptImage": "data:image/jpeg;base64,combo",
	})
	if !isErr {
		t.Fatalf("expected non-owner EDITOR dave to be denied executing carol's action")
	}

	// Missing receiptImage fails cleanly and reverts back to PENDING so Carol can retry with receiptImage!
	isErr, _ = callToolJSON(t, f, "tg-carol", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId": staged.ID,
	})
	if !isErr {
		t.Fatalf("expected pay_multi_bills without receiptImage to fail")
	}

	// Now Carol executes WITH receiptImage -> both bills marked PAID + slip reference recorded!
	isErr, paidRes := callToolJSON(t, f, "tg-carol", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId":     staged.ID,
		"receiptImage": "data:image/jpeg;base64,comboreceipt",
	})
	if isErr {
		t.Fatalf("expected carol pay_multi_bills with receiptImage to succeed, got %v", paidRes)
	}

	_, dupFound, _ := f.mcpRepo.HasSlipReference(ctx, f.groupID, "COMBO-REF-99")
	if !dupFound {
		t.Fatalf("expected COMBO-REF-99 to be recorded after pay_multi_bills")
	}
}

func TestHybridNoReceiptOptIn_PreviewGuardExecutionAndRESTIsolation(t *testing.T) {
	f := setupTestFixture(t)
	defer f.db.Close()
	ctx := context.Background()

	msx, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type: models.TypeExpense, Category: "Transportation", Description: "MSX", Amount: 5000, Date: "2026-05-10",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	inet, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type: models.TypeExpense, Category: "Utilities", Description: "Internet", Amount: 700, Date: "2026-05-12",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Dry-run preview detects missing receipt on MSX without failing
	updAmt := 750.0
	paidSt := models.StatusPaid
	isErr, dryRes := callToolJSON(t, f, "tg-alice", "-100123456", "batch_update_transactions", map[string]interface{}{
		"month": 5, "year": 2026, "dryRun": true,
		"updates": []map[string]interface{}{
			{"transactionId": inet.ID, "amount": updAmt},
			{"transactionId": msx.ID, "status": paidSt},
		},
	})
	if isErr {
		t.Fatalf("expected dryRun preview with missing receipt to succeed, got err: %v", dryRes)
	}
	if int(dryRes["missingReceiptCount"].(float64)) != 1 {
		t.Fatalf("expected missingReceiptCount=1, got %v", dryRes["missingReceiptCount"])
	}
	missingItems := dryRes["missingReceiptItems"].([]interface{})
	if len(missingItems) != 1 || missingItems[0] != "MSX" {
		t.Fatalf("expected missingReceiptItems=[MSX], got %v", missingItems)
	}
	warnings := dryRes["warnings"].([]interface{})
	if len(warnings) == 0 || !strings.Contains(warnings[0].(string), "MSX") {
		t.Fatalf("expected Thai missing-receipt warning mentioning MSX, got %v", warnings)
	}

	// 2. Non-dryRun without allowWithoutReceipt fails BEFORE mutating any row (Internet stays 700)
	isErr, errRes := callToolJSON(t, f, "tg-alice", "-100123456", "batch_update_transactions", map[string]interface{}{
		"month": 5, "year": 2026, "dryRun": false,
		"updates": []map[string]interface{}{
			{"transactionId": inet.ID, "amount": updAmt},
			{"transactionId": msx.ID, "status": paidSt},
		},
	})
	if !isErr {
		t.Fatalf("expected non-dryRun batch update without allowWithoutReceipt to fail")
	}
	inetCheck, _ := f.txRepo.GetByID(ctx, inet.ID, f.groupID)
	if inetCheck.Amount != 700 {
		t.Fatalf("expected atomic fail before mutations (Internet stays 700), got %v", inetCheck.Amount)
	}
	_ = errRes

	// 3. Staged batch_update_transactions: execute without opt-in fails & reverts PENDING; execute with opt-in succeeds
	batchPayload, _ := json.Marshal(models.BatchUpdateTransactionsRequest{
		Month: 5, Year: 2026, DryRun: false,
		Updates: []models.BatchUpdateTransactionItem{
			{MatchDescription: "MSX", Status: &paidSt},
		},
	})
	stagedBatch, err := f.mcpRepo.CreatePendingAction(ctx, f.groupID, f.ownerID, "-100123456", "batch_update_transactions", string(batchPayload), "Mark MSX paid")
	if err != nil {
		t.Fatal(err)
	}

	isErr, _ = callToolJSON(t, f, "tg-alice", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId": stagedBatch.ID,
	})
	if !isErr {
		t.Fatalf("expected staged batch update without allowWithoutReceipt to fail")
	}
	reverted, _ := f.mcpRepo.GetPendingAction(ctx, stagedBatch.ID, f.groupID)
	if reverted == nil || reverted.Status != "PENDING" {
		t.Fatalf("expected failed action to revert to PENDING, got %+v", reverted)
	}

	isErr, execBatchRes := callToolJSON(t, f, "tg-alice", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId":            stagedBatch.ID,
		"allowWithoutReceipt": true,
	})
	if isErr {
		t.Fatalf("expected staged batch update with allowWithoutReceipt=true to succeed, got %v", execBatchRes)
	}
	msxAfter, _ := f.txRepo.GetByID(ctx, msx.ID, f.groupID)
	if msxAfter.Status == nil || *msxAfter.Status != models.StatusPaid || msxAfter.PaidAmount == nil || *msxAfter.PaidAmount != 5000 {
		t.Fatalf("expected MSX to be PAID with paidAmount=5000, got %+v", msxAfter)
	}

	// 4. Staged single-item update_transaction with allowWithoutReceipt=true succeeds
	singlePayload, _ := json.Marshal(map[string]interface{}{
		"transactionId": inet.ID,
		"status":        "PAID",
	})
	stagedSingle, err := f.mcpRepo.CreatePendingAction(ctx, f.groupID, f.ownerID, "-100123456", "update_transaction", string(singlePayload), "Mark Internet paid")
	if err != nil {
		t.Fatal(err)
	}
	isErr, _ = callToolJSON(t, f, "tg-alice", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId": stagedSingle.ID,
	})
	if !isErr {
		t.Fatalf("expected staged update_transaction without opt-in to fail")
	}
	isErr, execSingleRes := callToolJSON(t, f, "tg-alice", "-100123456", "execute_pending_action", map[string]interface{}{
		"actionId":            stagedSingle.ID,
		"allowWithoutReceipt": true,
	})
	if isErr {
		t.Fatalf("expected staged update_transaction with allowWithoutReceipt=true to succeed, got %v", execSingleRes)
	}
	inetAfter, _ := f.txRepo.GetByID(ctx, inet.ID, f.groupID)
	if inetAfter.Status == nil || *inetAfter.Status != models.StatusPaid {
		t.Fatalf("expected Internet to be PAID, got %+v", inetAfter)
	}

	// 5. Web REST isolation: JSON unmarshaling into UpdateTransactionRequest / TelegramPayBillRequest ignores allowWithoutReceipt
	var webReq models.UpdateTransactionRequest
	if err := json.Unmarshal([]byte(`{"status":"PAID","allowWithoutReceipt":true}`), &webReq); err != nil {
		t.Fatal(err)
	}
	if webReq.AllowWithoutReceipt {
		t.Fatalf("expected json:\"-\" on UpdateTransactionRequest.AllowWithoutReceipt")
	}
	phone, err := f.txRepo.Create(ctx, models.CreateTransactionRequest{
		Type: models.TypeExpense, Category: "Utilities", Description: "Phone", Amount: 300, Date: "2026-05-15",
	}, f.ownerID, f.ownerID, f.groupID)
	if err != nil {
		t.Fatal(err)
	}
	if _, uErr := f.txRepo.Update(ctx, phone.ID, f.groupID, webReq); uErr == nil {
		t.Fatalf("expected repository Update with REST-unmarshaled request without receipt to fail")
	}
	var slipReq models.TelegramPayBillRequest
	if err := json.Unmarshal([]byte(`{"transactionId":"tx-1","allowWithoutReceipt":true}`), &slipReq); err != nil {
		t.Fatal(err)
	}
	if slipReq.AllowWithoutReceipt {
		t.Fatalf("expected json:\"-\" on TelegramPayBillRequest.AllowWithoutReceipt")
	}
}
