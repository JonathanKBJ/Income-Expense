package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
)

type toolEntry struct {
	def     ToolDefinition
	minRole models.GroupRole
	handler func(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error)
}

// buildToolRegistry constructs all Phase 1-3 MCP tools and their RBAC levels.
func (s *Server) buildToolRegistry() map[string]toolEntry {
	entries := []toolEntry{
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "list_transactions",
				Description: "List income and expense transactions and summary totals for a given month and year in the active group.",
				InputSchema: objSchema(map[string]interface{}{
					"month":   intProp("Month 1-12 (defaults to current Bangkok month)"),
					"year":    intProp("Year 2000-2100 (defaults to current Bangkok year)"),
					"type":    strProp("Optional filter: INCOME or EXPENSE"),
					"status":  strProp("Optional filter: PENDING or PAID"),
					"compact": boolProp("If true, returns only lightweight id/type/category/description/amount/userId"),
				}),
				Annotations: &ToolAnnotations{Title: "List Transactions", ReadOnlyHint: true},
			},
			handler: s.toolListTransactions,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "search_transactions",
				Description: "Search transactions by keyword, category, type, status, or amount range across or within months.",
				InputSchema: objSchema(map[string]interface{}{
					"query":     strProp("Keyword to match in description or category"),
					"month":     intProp("Optional month 1-12"),
					"year":      intProp("Optional year 2000-2100"),
					"type":      strProp("Optional INCOME or EXPENSE"),
					"status":    strProp("Optional PENDING or PAID"),
					"category":  strProp("Optional exact category name"),
					"minAmount": numProp("Minimum amount"),
					"maxAmount": numProp("Maximum amount"),
					"limit":     intProp("Max results (default 30, max 100)"),
				}),
				Annotations: &ToolAnnotations{Title: "Search Transactions", ReadOnlyHint: true},
			},
			handler: s.toolSearchTransactions,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_wallet_summary",
				Description: "Get per-member income, paid, pending, and net balance summary for a month/year.",
				InputSchema: objSchema(map[string]interface{}{
					"month": intProp("Month 1-12 (defaults to current month)"),
					"year":  intProp("Year 2000-2100 (defaults to current year)"),
				}),
				Annotations: &ToolAnnotations{Title: "Wallet Summary", ReadOnlyHint: true},
			},
			handler: s.toolGetWalletSummary,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_annual_summary",
				Description: "Get annual income, expense, net balance, monthly breakdown, and category breakdown for a year.",
				InputSchema: objSchema(map[string]interface{}{
					"year": intProp("Year 2000-2100 (defaults to current year)"),
				}),
				Annotations: &ToolAnnotations{Title: "Annual Summary", ReadOnlyHint: true},
			},
			handler: s.toolGetAnnualSummary,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "create_transaction",
				Description: "Create a single INCOME or EXPENSE transaction in the active group.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"type":            strProp("INCOME or EXPENSE"),
					"category":        strProp("Category name"),
					"description":     strProp("Item or transaction description"),
					"amount":          numProp("Positive amount in THB"),
					"date":            strProp("YYYY-MM-DD (defaults to today in Bangkok)"),
					"status":          strProp("For EXPENSE only: PENDING (default) or PAID"),
					"paidAmount":      numProp("For EXPENSE only: paid amount"),
					"billingCycle":    strProp("Optional YYYY-MM override"),
					"creditAccountId": strProp("Optional linked credit account ID"),
					"loanId":          strProp("Optional linked loan ID"),
					"userId":          strProp("Optional wallet owner user ID (group member)"),
				}, []string{"type", "category", "description", "amount"}),
				Annotations: &ToolAnnotations{Title: "Create Transaction"},
			},
			handler: s.toolCreateTransaction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "update_transaction",
				Description: "Update an existing transaction's amount, description, category, date, status, or paidAmount.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"transactionId":       strProp("Transaction ID"),
					"amount":              numProp("New amount"),
					"description":         strProp("New description"),
					"category":            strProp("New category"),
					"date":                strProp("New date YYYY-MM-DD"),
					"billingCycle":        strProp("New billingCycle YYYY-MM"),
					"status":              strProp("PENDING or PAID"),
					"paidAmount":          numProp("Paid amount"),
					"allowWithoutReceipt": boolProp("If true, explicitly allows marking an expense as PAID without a receipt image (voluntary opt-in)"),
				}, []string{"transactionId"}),
				Annotations: &ToolAnnotations{Title: "Update Transaction"},
			},
			handler: s.toolUpdateTransaction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "batch_update_transactions",
				Description: "Update or delete multiple transactions in a billing month at once (matched by transactionId or matchDescription). Supports dryRun preview with diff & anomaly warnings.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"month":               intProp("Billing month 1-12"),
					"year":                intProp("Billing year 2000-2100"),
					"dryRun":              boolProp("If true, computes diff preview without writing to DB"),
					"allowWithoutReceipt": boolProp("If true, explicitly allows marking expense(s) as PAID without a receipt image (voluntary opt-in)"),
					"updates": map[string]interface{}{
						"type":        "array",
						"description": "List of updates/deletions",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"transactionId":    strProp("Exact transaction ID"),
								"matchDescription": strProp("Description keyword to match within the month if transactionId is omitted"),
								"amount":           numProp("Updated amount"),
								"description":      strProp("Updated description"),
								"category":         strProp("Updated category"),
								"date":             strProp("Updated YYYY-MM-DD"),
								"status":           strProp("Updated status: PENDING or PAID"),
								"paidAmount":       numProp("Updated paid amount"),
								"delete":           boolProp("If true, delete this transaction"),
							},
						},
					},
				}, []string{"month", "year", "updates"}),
				Annotations: &ToolAnnotations{Title: "Batch Update Transactions", DestructiveHint: true},
			},
			handler: s.toolBatchUpdateTransactions,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "clone_month_transactions",
				Description: "Clone transactions from a source month/year to a target month/year (expenses become PENDING). Supports skipDuplicates, autoSyncCreditDues, filters, and dryRun preview.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"sourceMonth":         intProp("Source month 1-12"),
					"sourceYear":          intProp("Source year 2000-2100"),
					"targetMonth":         intProp("Target month 1-12"),
					"targetYear":          intProp("Target year 2000-2100"),
					"targetGroupId":       strProp("Optional target group ID"),
					"skipDuplicates":      boolProp("Skip items already present in target month (default true)"),
					"autoSyncCreditDues":  boolProp("Automatically update cloned credit/loan bills to current due amounts"),
					"types":               strArrayProp("Optional filter e.g. [\"EXPENSE\"]"),
					"categories":          strArrayProp("Optional category filter"),
					"excludeDescriptions": strArrayProp("Optional descriptions to exclude"),
					"dryRun":              boolProp("If true, previews cloned items without inserting"),
				}, []string{"sourceMonth", "sourceYear", "targetMonth", "targetYear"}),
				Annotations: &ToolAnnotations{Title: "Clone Month Transactions"},
			},
			handler: s.toolCloneMonth,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "delete_transactions",
				Description: "Delete one or more transactions by ID (supports dryRun preview).",
				InputSchema: objSchemaReq(map[string]interface{}{
					"transactionIds": strArrayProp("List of transaction IDs to delete"),
					"dryRun":         boolProp("If true, previews matching transactions without deleting"),
				}, []string{"transactionIds"}),
				Annotations: &ToolAnnotations{Title: "Delete Transactions", DestructiveHint: true},
			},
			handler: s.toolDeleteTransactions,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "preview_sync_credit_dues",
				Description: "Preview differences between dashboard bills and actual credit card / borrow loan dues for a month.",
				InputSchema: objSchema(map[string]interface{}{
					"month": intProp("Month 1-12 (defaults to current month)"),
					"year":  intProp("Year 2000-2100 (defaults to current year)"),
				}),
				Annotations: &ToolAnnotations{Title: "Preview Sync Credit Dues", ReadOnlyHint: true},
			},
			handler: s.toolPreviewSyncCreditDues,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "apply_sync_credit_dues",
				Description: "Apply credit card and loan due amounts onto dashboard transactions.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"updates": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"transactionId":   strProp("Transaction ID"),
								"amount":          numProp("Updated due amount"),
								"creditAccountId": strProp("Optional linked credit account ID"),
								"loanId":          strProp("Optional linked loan ID"),
							},
							"required": []string{"transactionId", "amount"},
						},
					},
				}, []string{"updates"}),
				Annotations: &ToolAnnotations{Title: "Apply Sync Credit Dues"},
			},
			handler: s.toolApplySyncCreditDues,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "match_slip_candidates",
				Description: "Evaluate and rank pending bills matching a bank slip (amount proximity, learned payee alias, bank/account hints, date, and multi-bill subset sums).",
				InputSchema: objSchemaReq(map[string]interface{}{
					"amount":        numProp("Transfer amount from slip"),
					"recipientName": strProp("Recipient/payee name on slip"),
					"recipientBank": strProp("Recipient bank name"),
					"memo":          strProp("Slip memo/note"),
					"date":          strProp("Slip date YYYY-MM-DD"),
					"refNo":         strProp("Slip reference number for duplicate detection"),
					"caption":       strProp("Optional user caption"),
					"month":         intProp("Optional billing month filter"),
					"year":          intProp("Optional billing year filter"),
				}, []string{"amount"}),
				Annotations: &ToolAnnotations{Title: "Match Slip Candidates", ReadOnlyHint: true},
			},
			handler: s.toolMatchSlipCandidates,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "pay_pending_bill",
				Description: "Mark a pending bill as PAID with optional receiptImage, amount adjustment, two-way credit/loan sync, and payee alias learning.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"transactionId":       strProp("Pending transaction ID"),
					"paidAmount":          numProp("Actual paid amount (defaults to bill amount)"),
					"receiptImage":        strProp("Receipt image data URI (data:image/jpeg;base64,...)"),
					"adjustAmountToPaid":  boolProp("If true, updates billed amount to match paidAmount"),
					"payeeName":           strProp("Raw payee name from slip to learn alias"),
					"bankName":            strProp("Bank name from slip"),
					"slipRefNo":           strProp("Slip reference ID for duplicate protection"),
					"allowWithoutReceipt": boolProp("If true, explicitly allows paying a pending bill without attaching a receipt image (voluntary opt-in)"),
				}, []string{"transactionId"}),
				Annotations: &ToolAnnotations{Title: "Pay Pending Bill"},
			},
			handler: s.toolPayPendingBill,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "manage_payee_aliases",
				Description: "List, upsert, or delete learned slip payee aliases for the active group.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"action":            strProp("list, upsert, or delete"),
					"id":                strProp("Alias ID (required for delete)"),
					"rawPayee":          strProp("Payee name as seen on bank slip (required for upsert)"),
					"bankName":          strProp("Optional bank name"),
					"targetDescription": strProp("Target bill description (required for upsert)"),
					"targetCategory":    strProp("Optional target category"),
				}, []string{"action"}),
				Annotations: &ToolAnnotations{Title: "Manage Payee Aliases"},
			},
			handler: s.toolManagePayeeAliases,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "list_categories",
				Description: "List available INCOME and EXPENSE categories for the active group.",
				InputSchema: objSchema(map[string]interface{}{
					"type": strProp("Optional INCOME or EXPENSE filter"),
				}),
				Annotations: &ToolAnnotations{Title: "List Categories", ReadOnlyHint: true},
			},
			handler: s.toolListCategories,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "list_my_groups",
				Description: "List all groups the authenticated user belongs to, along with the currently active group.",
				InputSchema: objSchema(map[string]interface{}{}),
				Annotations: &ToolAnnotations{Title: "List My Groups", ReadOnlyHint: true},
			},
			handler: s.toolListMyGroups,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "switch_active_group",
				Description: "Switch the active group for the current Telegram DM chat.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"groupId":   strProp("Target group ID"),
					"groupName": strProp("Optional group name if groupId is omitted"),
				}, []string{}),
				Annotations: &ToolAnnotations{Title: "Switch Active Group"},
			},
			handler: s.toolSwitchActiveGroup,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_usage_stats",
				Description: "Get daily free-tier quota and usage stats for Gemini, Cloudflare, Render, and Turso.",
				InputSchema: objSchema(map[string]interface{}{}),
				Annotations: &ToolAnnotations{Title: "Get Usage Stats", ReadOnlyHint: true},
			},
			handler: s.toolGetUsageStats,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "stage_pending_action",
				Description: "Stage a Tier-2 mutation with a preview message so the user can confirm via Telegram inline buttons.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"toolName":    strProp("Tool name to run upon confirmation"),
					"payload":     map[string]interface{}{"type": "object", "description": "JSON arguments for the tool"},
					"previewText": strProp("Human-readable summary preview"),
				}, []string{"toolName", "payload", "previewText"}),
				Annotations: &ToolAnnotations{Title: "Stage Pending Action"},
			},
			handler: s.toolStagePendingAction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "execute_pending_action",
				Description: "Confirm and execute a previously staged Tier-2 pending action by ID.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"actionId":            strProp("Pending action ID"),
					"receiptImage":        strProp("Optional receipt image data URI for staged slip payment actions"),
					"allowWithoutReceipt": boolProp("If true, explicitly confirms marking pending expense(s) as PAID without a receipt image"),
				}, []string{"actionId"}),
				Annotations: &ToolAnnotations{Title: "Execute Pending Action", DestructiveHint: true},
			},
			handler: s.toolExecutePendingAction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "cancel_pending_action",
				Description: "Cancel a previously staged pending action by ID.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"actionId": strProp("Pending action ID"),
				}, []string{"actionId"}),
				Annotations: &ToolAnnotations{Title: "Cancel Pending Action"},
			},
			handler: s.toolCancelPendingAction,
		},
	}

	entries = append(entries, s.phase4ToolEntries()...)

	reg := make(map[string]toolEntry, len(entries))
	for _, e := range entries {
		reg[e.def.Name] = e
	}
	return reg
}

func currentBangkokMonthYear() (int, int) {
	now := time.Now().In(bangkokLoc)
	return int(now.Month()), now.Year()
}

func (s *Server) toolListTransactions(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Month   int    `json:"month"`
		Year    int    `json:"year"`
		Type    string `json:"type"`
		Status  string `json:"status"`
		Compact bool   `json:"compact"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return nil, err
		}
	}
	defM, defY := currentBangkokMonthYear()
	if args.Month == 0 {
		args.Month = defM
	}
	if args.Year == 0 {
		args.Year = defY
	}
	if args.Month < 1 || args.Month > 12 || args.Year < 2000 || args.Year > 2100 {
		return nil, errors.New("invalid month or year")
	}

	if args.Compact && args.Type == "" && args.Status == "" {
		return s.ops.txRepo.GetByMonthYearCompact(ctx, args.Month, args.Year, actor.GroupID)
	}

	res, err := s.ops.txRepo.GetByMonthYear(ctx, args.Month, args.Year, actor.GroupID)
	if err != nil {
		return nil, err
	}

	type txView struct {
		models.Transaction
		HasReceipt bool `json:"hasReceipt"`
	}
	filtered := make([]txView, 0, len(res.Transactions))
	wantType := strings.ToUpper(strings.TrimSpace(args.Type))
	wantStatus := strings.ToUpper(strings.TrimSpace(args.Status))
	for _, tx := range res.Transactions {
		if wantType != "" && string(tx.Type) != wantType {
			continue
		}
		if wantStatus != "" {
			if tx.Status == nil || string(*tx.Status) != wantStatus {
				continue
			}
		}
		hasRcpt := tx.ReceiptImage != nil && *tx.ReceiptImage != ""
		tx.ReceiptImage = nil // Strip heavy base64 payload for LLM context
		filtered = append(filtered, txView{Transaction: tx, HasReceipt: hasRcpt})
	}

	return map[string]interface{}{
		"month":        args.Month,
		"year":         args.Year,
		"groupId":      actor.GroupID,
		"groupName":    actor.GroupName,
		"summary":      res.Summary,
		"count":        len(filtered),
		"transactions": filtered,
	}, nil
}

func (s *Server) toolSearchTransactions(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.SearchTransactionsRequest
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &req); err != nil {
			return nil, err
		}
	}
	txs, err := s.ops.mcpRepo.SearchTransactions(ctx, actor.GroupID, req)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"count":        len(txs),
		"transactions": txs,
	}, nil
}

func (s *Server) toolGetWalletSummary(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Month int `json:"month"`
		Year  int `json:"year"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	defM, defY := currentBangkokMonthYear()
	if args.Month == 0 {
		args.Month = defM
	}
	if args.Year == 0 {
		args.Year = defY
	}
	return s.ops.txRepo.GetWalletSummary(ctx, args.Month, args.Year, actor.GroupID)
}

func (s *Server) toolGetAnnualSummary(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Year int `json:"year"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	_, defY := currentBangkokMonthYear()
	if args.Year == 0 {
		args.Year = defY
	}

	var filterUserID string
	if settings, err := s.ops.groupRepo.GetGroupSettings(ctx, actor.GroupID); err == nil && !settings.ShareAnnual {
		filterUserID = actor.UserID
	}
	res, err := s.ops.txRepo.GetAnnualSummary(ctx, args.Year, actor.GroupID, filterUserID)
	if err != nil {
		return nil, err
	}
	if res.MonthlyData == nil {
		res.MonthlyData = []models.MonthlySummary{}
	}
	if res.CategoryData == nil {
		res.CategoryData = []models.CategorySummary{}
	}
	return res, nil
}

func (s *Server) toolCreateTransaction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.CreateTransactionRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	req.Type = models.TransactionType(strings.ToUpper(string(req.Type)))
	if req.Date == "" {
		req.Date = time.Now().In(bangkokLoc).Format("2006-01-02")
	}
	if req.Type == models.TypeExpense && req.Status != nil && *req.Status == models.StatusPaid && req.PaidAmount == nil {
		amt := req.Amount
		req.PaidAmount = &amt
	}
	if err := middleware.ValidateCreateRequest(&req); err != nil {
		return nil, err
	}

	ownerID := actor.UserID
	if req.UserID != nil && *req.UserID != "" && *req.UserID != actor.UserID {
		if _, err := s.ops.groupRepo.GetMemberRole(ctx, actor.GroupID, *req.UserID); err != nil {
			return nil, errors.New("owner is not a member of this group")
		}
		ownerID = *req.UserID
	}

	tx, err := s.ops.txRepo.Create(ctx, req, ownerID, actor.UserID, actor.GroupID)
	if err != nil {
		return nil, err
	}
	if tx.Status != nil && *tx.Status == models.StatusPaid {
		dummyOld := *tx
		st := models.StatusPending
		dummyOld.Status = &st
		s.ops.syncPaidTransition(ctx, &dummyOld, tx, actor)
	}
	s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "CREATE_TRANSACTION", "transaction", tx.ID,
		fmt.Sprintf(`{"amount":%.2f,"type":"%s","category":"%s","source":"%s"}`, tx.Amount, tx.Type, tx.Category, actor.Source))
	tx.ReceiptImage = nil
	return tx, nil
}

func (s *Server) toolUpdateTransaction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		TransactionID       string `json:"transactionId"`
		OptInWithoutReceipt bool   `json:"allowWithoutReceipt,omitempty"`
		models.UpdateTransactionRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.TransactionID == "" {
		return nil, errors.New("transactionId is required")
	}
	if args.Status != nil {
		st := models.ExpenseStatus(strings.ToUpper(string(*args.Status)))
		args.Status = &st
	}
	req := args.UpdateTransactionRequest
	req.AllowWithoutReceipt = args.OptInWithoutReceipt
	existing, err := s.ops.txRepo.GetByID(ctx, args.TransactionID, actor.GroupID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("transaction not found")
	}
	if err := middleware.ValidateUpdateRequest(&req, existing); err != nil {
		return nil, err
	}
	updated, err := s.ops.txRepo.Update(ctx, args.TransactionID, actor.GroupID, req)
	if err != nil {
		return nil, err
	}
	s.ops.syncPaidTransition(ctx, existing, updated, actor)
	withoutRcpt := req.AllowWithoutReceipt && req.Status != nil && *req.Status == models.StatusPaid &&
		existing.Type == models.TypeExpense &&
		(req.ReceiptImage == nil || *req.ReceiptImage == "") &&
		(existing.ReceiptImage == nil || *existing.ReceiptImage == "")
	s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "UPDATE_TRANSACTION", "transaction", updated.ID,
		fmt.Sprintf(`{"amount":%.2f,"type":"%s","category":"%s","source":"%s","withoutReceipt":%t}`, updated.Amount, updated.Type, updated.Category, actor.Source, withoutRcpt))
	updated.ReceiptImage = nil
	return updated, nil
}

func (s *Server) toolBatchUpdateTransactions(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.BatchUpdateTransactionsRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	return s.ops.BatchUpdateTransactions(ctx, actor, req)
}

func (s *Server) toolCloneMonth(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.CloneMonthRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	return s.ops.CloneMonth(ctx, actor, req)
}

func (s *Server) toolDeleteTransactions(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		TransactionIDs []string `json:"transactionIds"`
		DryRun         bool     `json:"dryRun"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if len(args.TransactionIDs) == 0 {
		return nil, errors.New("transactionIds must not be empty")
	}

	previewItems := make([]map[string]interface{}, 0, len(args.TransactionIDs))
	for _, id := range args.TransactionIDs {
		tx, err := s.ops.txRepo.GetByID(ctx, id, actor.GroupID)
		if err != nil {
			return nil, err
		}
		if tx == nil {
			return nil, fmt.Errorf("transaction %s not found in group", id)
		}
		previewItems = append(previewItems, map[string]interface{}{
			"id":          tx.ID,
			"type":        tx.Type,
			"category":    tx.Category,
			"description": tx.Description,
			"amount":      tx.Amount,
			"date":        tx.Date,
		})
	}

	if args.DryRun {
		return map[string]interface{}{
			"dryRun":       true,
			"deletedCount": len(previewItems),
			"items":        previewItems,
		}, nil
	}

	if err := s.ops.txRepo.DeleteBatch(ctx, args.TransactionIDs, actor.GroupID); err != nil {
		return nil, err
	}
	for _, id := range args.TransactionIDs {
		s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "DELETE_TRANSACTION", "transaction", id, "")
	}
	return map[string]interface{}{
		"dryRun":       false,
		"deletedCount": len(args.TransactionIDs),
		"items":        previewItems,
	}, nil
}

func (s *Server) toolPreviewSyncCreditDues(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Month int `json:"month"`
		Year  int `json:"year"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	defM, defY := currentBangkokMonthYear()
	if args.Month == 0 {
		args.Month = defM
	}
	if args.Year == 0 {
		args.Year = defY
	}
	return s.ops.ComputeSyncDuesPreview(ctx, actor, args.Month, args.Year)
}

func (s *Server) toolApplySyncCreditDues(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.ApplySyncDuesRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	if err := s.ops.txRepo.BatchUpdateCreditLoanMapping(ctx, actor.GroupID, req.Updates); err != nil {
		return nil, err
	}
	return models.ApplySyncDuesResponse{UpdatedCount: len(req.Updates)}, nil
}

func (s *Server) toolMatchSlipCandidates(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.MatchSlipRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	return s.ops.MatchSlipCandidates(ctx, actor, req)
}

func (s *Server) toolPayPendingBill(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		OptInWithoutReceipt bool `json:"allowWithoutReceipt,omitempty"`
		models.TelegramPayBillRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	req := args.TelegramPayBillRequest
	req.TelegramUserID = actor.UserID
	req.AllowWithoutReceipt = args.OptInWithoutReceipt
	tx, err := s.ops.PayPendingBillWithSync(ctx, actor, req)
	if err != nil {
		return nil, err
	}
	tx.ReceiptImage = nil
	return tx, nil
}

func (s *Server) toolManagePayeeAliases(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Action            string `json:"action"`
		ID                string `json:"id"`
		RawPayee          string `json:"rawPayee"`
		BankName          string `json:"bankName"`
		TargetDescription string `json:"targetDescription"`
		TargetCategory    string `json:"targetCategory"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(args.Action)) {
	case "list":
		aliases, err := s.ops.mcpRepo.ListPayeeAliases(ctx, actor.GroupID)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"count": len(aliases), "aliases": aliases}, nil
	case "upsert":
		if !hasMinGroupRole(actor, models.RoleEditor) || !hasPATWriteScope(actor) {
			return nil, errors.New("insufficient permissions (EDITOR + write scope required)")
		}
		norm := NormalizePayeeName(args.RawPayee)
		if norm == "" || strings.TrimSpace(args.TargetDescription) == "" {
			return nil, errors.New("rawPayee and targetDescription are required")
		}
		return s.ops.mcpRepo.UpsertPayeeAlias(ctx, &models.PayeeAlias{
			GroupID:           actor.GroupID,
			NormalizedPayee:   norm,
			RawPayee:          strings.TrimSpace(args.RawPayee),
			BankName:          strings.TrimSpace(args.BankName),
			TargetDescription: strings.TrimSpace(args.TargetDescription),
			TargetCategory:    strings.TrimSpace(args.TargetCategory),
		})
	case "delete":
		if !hasMinGroupRole(actor, models.RoleEditor) || !hasPATWriteScope(actor) {
			return nil, errors.New("insufficient permissions (EDITOR + write scope required)")
		}
		if args.ID == "" {
			return nil, errors.New("id is required for delete")
		}
		if err := s.ops.mcpRepo.DeletePayeeAlias(ctx, actor.GroupID, args.ID); err != nil {
			return nil, err
		}
		return map[string]interface{}{"deleted": true, "id": args.ID}, nil
	default:
		return nil, errors.New("action must be list, upsert, or delete")
	}
}

func (s *Server) toolListCategories(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Type string `json:"type"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	cats, err := s.ops.catRepo.GetAll(ctx, actor.UserID, actor.GroupID, strings.ToUpper(strings.TrimSpace(args.Type)))
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"count": len(cats), "categories": cats}, nil
}

func (s *Server) toolListMyGroups(ctx context.Context, actor *models.ActorContext, _ json.RawMessage) (interface{}, error) {
	groups, err := s.ops.groupRepo.ListUserGroups(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"activeGroupId":   actor.GroupID,
		"activeGroupName": actor.GroupName,
		"groups":          groups,
	}, nil
}

func (s *Server) toolSwitchActiveGroup(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		GroupID   string `json:"groupId"`
		GroupName string `json:"groupName"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	groups, err := s.ops.groupRepo.ListUserGroups(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	var chosenID, chosenName string
	for _, g := range groups {
		if args.GroupID != "" && g.ID == args.GroupID {
			chosenID, chosenName = g.ID, g.Name
			break
		}
		if args.GroupName != "" && strings.Contains(strings.ToLower(g.Name), strings.ToLower(strings.TrimSpace(args.GroupName))) {
			chosenID, chosenName = g.ID, g.Name
			break
		}
	}
	if chosenID == "" {
		return nil, errors.New("matching group not found for this user")
	}
	if actor.ChatID != "" && strings.HasPrefix(actor.ChatID, "-") {
		return nil, errors.New("cannot switch groups inside a group-bound chat; use a private DM with the bot")
	}
	if actor.ChatID != "" {
		if err := s.ops.mcpRepo.SetActiveGroupForChat(ctx, actor.ChatID, actor.UserID, chosenID); err != nil {
			return nil, err
		}
	}
	return map[string]interface{}{
		"activeGroupId":   chosenID,
		"activeGroupName": chosenName,
	}, nil
}

func (s *Server) toolGetUsageStats(ctx context.Context, _ *models.ActorContext, _ json.RawMessage) (interface{}, error) {
	return s.ops.telegramRepo.GetUsageStats(ctx)
}

func (s *Server) toolStagePendingAction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		ToolName    string          `json:"toolName"`
		Payload     json.RawMessage `json:"payload"`
		PreviewText string          `json:"previewText"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.ToolName == "" || len(args.Payload) == 0 || args.PreviewText == "" {
		return nil, errors.New("toolName, payload, and previewText are required")
	}
	return s.ops.mcpRepo.CreatePendingAction(ctx, actor.GroupID, actor.UserID, actor.ChatID, args.ToolName, string(args.Payload), args.PreviewText)
}

func (s *Server) toolExecutePendingAction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		ActionID            string `json:"actionId"`
		ReceiptImage        string `json:"receiptImage,omitempty"`
		AllowWithoutReceipt bool   `json:"allowWithoutReceipt,omitempty"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.ActionID == "" {
		return nil, errors.New("actionId is required")
	}
	if !hasPATWriteScope(actor) {
		return nil, errors.New("forbidden: write scope required for this PAT")
	}

	act, err := s.ops.mcpRepo.GetPendingAction(ctx, args.ActionID, actor.GroupID)
	if err != nil {
		return nil, err
	}
	if act == nil {
		return nil, errors.New("pending action not found for this group")
	}
	if act.Status != "PENDING" {
		return nil, fmt.Errorf("action already %s", strings.ToLower(act.Status))
	}
	if exp, pErr := time.Parse(time.RFC3339, act.ExpiresAt); pErr == nil && time.Now().UTC().After(exp) {
		_, _ = s.ops.mcpRepo.UpdatePendingActionStatus(ctx, act.ID, actor.GroupID, "EXPIRED")
		return nil, errors.New("pending action has expired; please issue the command again")
	}
	if act.UserID != actor.UserID && actor.GroupRole != models.RoleOwner {
		return nil, errors.New("only the requester or group owner can confirm this action")
	}

	// Pre-validate delegated tool permissions before claiming status
	switch act.ToolName {
	case "update_transaction", "pay_pending_bill",
		"create_credit_account", "update_credit_account", "delete_credit_account",
		"reconcile_credit_account", "delete_credit_transaction", "manage_credit_installment",
		"create_loan", "update_loan", "delete_loan", "delete_loan_entry",
		"update_group_settings", "manage_categories":
		entry, ok := s.tools[act.ToolName]
		if !ok {
			return nil, fmt.Errorf("unknown staged tool: %s", act.ToolName)
		}
		if !hasMinGroupRole(actor, entry.minRole) {
			return nil, fmt.Errorf("forbidden: role %s required for %s", entry.minRole, act.ToolName)
		}
	}

	// Atomically claim PENDING -> CONFIRMED before executing to prevent duplicate runs
	claimed, err := s.ops.mcpRepo.UpdatePendingActionStatus(ctx, act.ID, actor.GroupID, "CONFIRMED")
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, errors.New("action already processed or in progress")
	}

	var res interface{}
	var execErr error
	mutatedCount := 0

	switch act.ToolName {
	case "clone_month_transactions":
		var p models.CloneMonthRequest
		if execErr = json.Unmarshal([]byte(act.PayloadJSON), &p); execErr == nil {
			p.DryRun = false
			res, execErr = s.ops.CloneMonth(ctx, actor, p)
		}
	case "batch_update_transactions":
		var p models.BatchUpdateTransactionsRequest
		if execErr = json.Unmarshal([]byte(act.PayloadJSON), &p); execErr == nil {
			p.DryRun = false
			if args.AllowWithoutReceipt {
				p.AllowWithoutReceipt = true
			}
			res, execErr = s.ops.BatchUpdateTransactions(ctx, actor, p)
		}
	case "update_transaction", "pay_pending_bill":
		payload := json.RawMessage(act.PayloadJSON)
		if args.AllowWithoutReceipt {
			var rawMap map[string]interface{}
			if execErr = json.Unmarshal([]byte(act.PayloadJSON), &rawMap); execErr == nil {
				if rawMap == nil {
					rawMap = map[string]interface{}{}
				}
				rawMap["allowWithoutReceipt"] = true
				payload, execErr = json.Marshal(rawMap)
			}
		}
		if execErr == nil {
			entry := s.tools[act.ToolName]
			res, execErr = entry.handler(ctx, actor, payload)
		}
	case "delete_transactions":
		var p struct {
			TransactionIDs []string `json:"transactionIds"`
			DryRun         bool     `json:"dryRun"`
		}
		if execErr = json.Unmarshal([]byte(act.PayloadJSON), &p); execErr == nil {
			p.DryRun = false
			raw, _ := json.Marshal(p)
			res, execErr = s.toolDeleteTransactions(ctx, actor, raw)
		}
	case "apply_sync_credit_dues":
		res, execErr = s.toolApplySyncCreditDues(ctx, actor, json.RawMessage(act.PayloadJSON))
	case "create_credit_account", "update_credit_account", "delete_credit_account",
		"reconcile_credit_account", "delete_credit_transaction", "manage_credit_installment",
		"create_loan", "update_loan", "delete_loan", "delete_loan_entry",
		"update_group_settings", "manage_categories":
		entry := s.tools[act.ToolName]
		res, execErr = entry.handler(ctx, actor, json.RawMessage(act.PayloadJSON))
	case "pay_multi_bills":
		var p struct {
			TransactionIDs []string `json:"transactionIds"`
			ReceiptImage   string   `json:"receiptImage,omitempty"`
			SlipRefNo      string   `json:"slipRefNo,omitempty"`
		}
		if execErr = json.Unmarshal([]byte(act.PayloadJSON), &p); execErr == nil {
			if p.ReceiptImage == "" && args.ReceiptImage != "" {
				p.ReceiptImage = args.ReceiptImage
			}
			paidList := make([]string, 0, len(p.TransactionIDs))
			for _, id := range p.TransactionIDs {
				tx, pErr := s.ops.PayPendingBillWithSync(ctx, actor, models.TelegramPayBillRequest{
					TransactionID: id,
					ReceiptImage:  p.ReceiptImage,
					SlipRefNo:     p.SlipRefNo,
				})
				if pErr != nil {
					execErr = pErr
					break
				}
				mutatedCount++
				paidList = append(paidList, tx.Description)
			}
			if execErr == nil {
				res = map[string]interface{}{"paidCount": len(paidList), "descriptions": paidList}
			}
		}
	default:
		execErr = fmt.Errorf("unsupported staged tool: %s", act.ToolName)
	}

	if execErr != nil {
		if mutatedCount == 0 {
			_ = s.ops.mcpRepo.RevertPendingActionToPending(ctx, act.ID, actor.GroupID)
		}
		return nil, execErr
	}

	return map[string]interface{}{
		"actionId":    act.ID,
		"toolName":    act.ToolName,
		"status":      "CONFIRMED",
		"previewText": act.PreviewText,
		"result":      res,
	}, nil
}

func (s *Server) toolCancelPendingAction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		ActionID string `json:"actionId"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.ActionID == "" {
		return nil, errors.New("actionId is required")
	}
	if !hasPATWriteScope(actor) {
		return nil, errors.New("forbidden: write scope required for this PAT")
	}
	act, err := s.ops.mcpRepo.GetPendingAction(ctx, args.ActionID, actor.GroupID)
	if err != nil {
		return nil, err
	}
	if act == nil {
		return nil, errors.New("pending action not found for this group")
	}
	if act.UserID != actor.UserID && actor.GroupRole != models.RoleOwner {
		return nil, errors.New("only the requester or group owner can cancel this action")
	}
	ok, err := s.ops.mcpRepo.UpdatePendingActionStatus(ctx, args.ActionID, actor.GroupID, "CANCELLED")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("pending action not found or already resolved")
	}
	return map[string]interface{}{
		"actionId": args.ActionID,
		"status":   "CANCELLED",
	}, nil
}

func objSchema(props map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": props,
	}
}

func objSchemaReq(props map[string]interface{}, required []string) map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": props,
		"required":   required,
	}
}

func strProp(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "string", "description": desc}
}

func intProp(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "integer", "description": desc}
}

func numProp(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "number", "description": desc}
}

func boolProp(desc string) map[string]interface{} {
	return map[string]interface{}{"type": "boolean", "description": desc}
}

func strArrayProp(desc string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "array",
		"description": desc,
		"items":       map[string]interface{}{"type": "string"},
	}
}
