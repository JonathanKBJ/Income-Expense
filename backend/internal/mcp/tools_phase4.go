package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/models"
)

func (s *Server) phase4ToolEntries() []toolEntry {
	return []toolEntry{
		// --- Credit Accounts & Installments (9 tools) ---
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "list_credit_accounts",
				Description: "List all credit cards, cash cards, and personal loans in the active group along with utilization, available credit, monthly due, and summary totals.",
				InputSchema: objSchema(map[string]interface{}{}),
				Annotations: &ToolAnnotations{Title: "List Credit Accounts", ReadOnlyHint: true},
			},
			handler: s.toolListCreditAccounts,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_credit_account_detail",
				Description: "Get full details of one credit account by accountId or fuzzy accountName (balances, statement snapshot, due this month, installments, recent transactions).",
				InputSchema: objSchema(map[string]interface{}{
					"accountId":   strProp("Credit account ID"),
					"accountName": strProp("Fuzzy credit account or bank name (e.g. UOB TMRW)"),
				}),
				Annotations: &ToolAnnotations{Title: "Get Credit Account Detail", ReadOnlyHint: true},
			},
			handler: s.toolGetCreditAccountDetail,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "create_credit_account",
				Description: "Create a new credit card, cash card, or personal loan account.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"name":                strProp("Account name (e.g. UOB TMRW)"),
					"type":                strProp("CREDIT_CARD, CASH_CARD, or PERSONAL_LOAN"),
					"bank":                strProp("Bank name"),
					"creditLimit":         numProp("Credit limit in THB"),
					"currentBalance":      numProp("Current outstanding balance"),
					"statementDay":        intProp("Monthly statement day (1-31)"),
					"paymentDueDay":       intProp("Monthly payment due day (1-31)"),
					"interestRate":        numProp("Annual interest rate (%)"),
					"minPaymentRate":      numProp("Minimum payment rate (%)"),
					"minPaymentFloor":     numProp("Minimum payment floor in THB"),
					"minPaymentCalcMode":  strProp("BALANCE_PERCENT, PRINCIPAL_PERCENT_PLUS_INTEREST, or INTEREST_ONLY"),
					"notes":               strProp("Optional notes"),
					"statementDate":       strProp("Optional snapshot statementDate YYYY-MM-DD"),
					"statementBalance":    numProp("Optional snapshot statementBalance"),
					"statementMinimumDue": numProp("Optional snapshot statementMinimumDue"),
					"statementDueDate":    strProp("Optional snapshot statementDueDate YYYY-MM-DD"),
				}, []string{"name", "type"}),
				Annotations: &ToolAnnotations{Title: "Create Credit Account"},
			},
			handler: s.toolCreateCreditAccount,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "update_credit_account",
				Description: "Update credit account settings, balance, or official statement snapshot (statementDate, statementBalance, statementMinimumDue, statementDueDate, or clearStatement).",
				InputSchema: objSchemaReq(map[string]interface{}{
					"accountId":           strProp("Credit account ID"),
					"name":                strProp("Account name"),
					"bank":                strProp("Bank name"),
					"creditLimit":         numProp("Credit limit"),
					"currentBalance":      numProp("Current balance"),
					"statementDay":        intProp("Statement day (1-31)"),
					"paymentDueDay":       intProp("Payment due day (1-31)"),
					"statementDate":       strProp("Statement date YYYY-MM-DD (all 4 statement fields required together)"),
					"statementBalance":    numProp("Statement balance"),
					"statementMinimumDue": numProp("Statement minimum due"),
					"statementDueDate":    strProp("Statement due date YYYY-MM-DD"),
					"clearStatement":      boolProp("Clear statement snapshot"),
					"interestRate":        numProp("Annual interest rate (%)"),
					"minPaymentRate":      numProp("Minimum payment rate (%)"),
					"minPaymentFloor":     numProp("Minimum payment floor"),
					"minPaymentCalcMode":  strProp("BALANCE_PERCENT, PRINCIPAL_PERCENT_PLUS_INTEREST, or INTEREST_ONLY"),
					"status":              strProp("ACTIVE or CLOSED"),
					"notes":               strProp("Notes"),
				}, []string{"accountId"}),
				Annotations: &ToolAnnotations{Title: "Update Credit Account"},
			},
			handler: s.toolUpdateCreditAccount,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "delete_credit_account",
				Description: "Delete a credit account and its installments/transactions.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"accountId": strProp("Credit account ID"),
				}, []string{"accountId"}),
				Annotations: &ToolAnnotations{Title: "Delete Credit Account", DestructiveHint: true},
			},
			handler: s.toolDeleteCreditAccount,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "reconcile_credit_account",
				Description: "Adopt or reconcile a credit account's official split balances (principal, interest, fee) as of a specific date.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"accountId":        strProp("Credit account ID"),
					"asOfDate":         strProp("As-of date YYYY-MM-DD"),
					"principalBalance": numProp("Official principal balance"),
					"interestBalance":  numProp("Official accrued interest balance"),
					"feeBalance":       numProp("Official fee balance"),
					"note":             strProp("Reconciliation note"),
					"creditLimitBasis": strProp("Optional PRINCIPAL or TOTAL_EXPOSURE"),
					"allocationOrder":  strProp("Optional FEES_INTEREST_PRINCIPAL"),
				}, []string{"accountId", "asOfDate", "principalBalance", "interestBalance", "feeBalance"}),
				Annotations: &ToolAnnotations{Title: "Reconcile Credit Account", DestructiveHint: true},
			},
			handler: s.toolReconcileCreditAccount,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "add_credit_transaction",
				Description: "Record a CHARGE or PAYMENT transaction on a credit account.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"accountId":       strProp("Credit account ID"),
					"type":            strProp("CHARGE or PAYMENT"),
					"amount":          numProp("Positive amount in THB"),
					"date":            strProp("YYYY-MM-DD (defaults to today in Bangkok)"),
					"description":     strProp("Description"),
					"paymentType":     strProp("Optional FULL, MINIMUM, CUSTOM, or INSTALLMENT"),
					"installmentId":   strProp("Optional linked installment ID"),
					"principalAmount": numProp("Optional split principal amount"),
					"interestAmount":  numProp("Optional split interest amount"),
					"feeAmount":       numProp("Optional split fee amount"),
				}, []string{"accountId", "type", "amount"}),
				Annotations: &ToolAnnotations{Title: "Add Credit Transaction"},
			},
			handler: s.toolAddCreditTransaction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "delete_credit_transaction",
				Description: "Delete a specific transaction from a credit account.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"accountId":     strProp("Credit account ID"),
					"transactionId": strProp("Credit transaction ID"),
				}, []string{"accountId", "transactionId"}),
				Annotations: &ToolAnnotations{Title: "Delete Credit Transaction", DestructiveHint: true},
			},
			handler: s.toolDeleteCreditTransaction,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "manage_credit_installment",
				Description: "Add, update, settle early, or delete a credit account installment plan.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"action":           strProp("add, update, settle_early, or delete"),
					"accountId":        strProp("Credit account ID"),
					"installmentId":    strProp("Installment ID (required for update/settle_early/delete)"),
					"itemName":         strProp("Item name (for add/update)"),
					"totalAmount":      numProp("Total amount (for add/update)"),
					"monthlyAmount":    numProp("Monthly installment amount (for add/update)"),
					"totalTerms":       intProp("Total terms (for add/update)"),
					"paidTerms":        intProp("Paid terms (for add/update)"),
					"startDate":        strProp("Start date YYYY-MM-DD (for add)"),
					"endDate":          strProp("End date YYYY-MM-DD"),
					"interestRate":     numProp("Interest rate (%)"),
					"interestType":     strProp("FLAT or EFFECTIVE"),
					"remainingBalance": numProp("Remaining balance"),
					"status":           strProp("ACTIVE or COMPLETED (for update)"),
					"settlementDate":   strProp("YYYY-MM-DD (for settle_early)"),
					"note":             strProp("Notes or early settlement note"),
				}, []string{"action", "accountId"}),
				Annotations: &ToolAnnotations{Title: "Manage Credit Installment", DestructiveHint: true},
			},
			handler: s.toolManageCreditInstallment,
		},

		// --- Loans (7 tools) ---
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "list_loans",
				Description: "List all BORROW and LEND loans in the active group along with outstanding balance and progress.",
				InputSchema: objSchema(map[string]interface{}{}),
				Annotations: &ToolAnnotations{Title: "List Loans", ReadOnlyHint: true},
			},
			handler: s.toolListLoans,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_loan_detail",
				Description: "Get full detail and entries of one loan by loanId or fuzzy loanName.",
				InputSchema: objSchema(map[string]interface{}{
					"loanId":   strProp("Loan ID"),
					"loanName": strProp("Fuzzy loan name or counterparty"),
				}),
				Annotations: &ToolAnnotations{Title: "Get Loan Detail", ReadOnlyHint: true},
			},
			handler: s.toolGetLoanDetail,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "create_loan",
				Description: "Create a new BORROW (debt owed) or LEND (money lent out) loan.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"type":              strProp("BORROW or LEND"),
					"name":              strProp("Loan name"),
					"counterparty":      strProp("Lender or borrower name"),
					"principal":         numProp("Positive principal amount"),
					"termMonths":        intProp("Optional term length in months"),
					"installmentAmount": numProp("Optional monthly installment"),
					"paymentDay":        intProp("Optional monthly payment day (1-31)"),
					"interestRate":      numProp("Optional annual interest rate (%)"),
					"startDate":         strProp("YYYY-MM-DD (defaults to today)"),
					"endDate":           strProp("Optional YYYY-MM-DD"),
					"notes":             strProp("Optional notes"),
				}, []string{"type", "name", "counterparty", "principal"}),
				Annotations: &ToolAnnotations{Title: "Create Loan"},
			},
			handler: s.toolCreateLoan,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "update_loan",
				Description: "Update an existing loan's metadata, installment amount, payment day, or status.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"loanId":            strProp("Loan ID"),
					"name":              strProp("Loan name"),
					"counterparty":      strProp("Counterparty"),
					"principal":         numProp("Principal amount"),
					"termMonths":        intProp("Term months"),
					"installmentAmount": numProp("Installment amount"),
					"paymentDay":        intProp("Payment day 1-31"),
					"interestRate":      numProp("Interest rate"),
					"endDate":           strProp("End date YYYY-MM-DD"),
					"status":            strProp("ACTIVE or CLOSED"),
					"notes":             strProp("Notes"),
				}, []string{"loanId"}),
				Annotations: &ToolAnnotations{Title: "Update Loan"},
			},
			handler: s.toolUpdateLoan,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "delete_loan",
				Description: "Delete a loan and its entries.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"loanId": strProp("Loan ID"),
				}, []string{"loanId"}),
				Annotations: &ToolAnnotations{Title: "Delete Loan", DestructiveHint: true},
			},
			handler: s.toolDeleteLoan,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "add_loan_entry",
				Description: "Record a loan payment or movement (WITHDRAWAL, DEPOSIT, or INSTALLMENT).",
				InputSchema: objSchemaReq(map[string]interface{}{
					"loanId":      strProp("Loan ID"),
					"entryType":   strProp("WITHDRAWAL, DEPOSIT, or INSTALLMENT"),
					"amount":      numProp("Positive amount"),
					"date":        strProp("YYYY-MM-DD (defaults to today)"),
					"description": strProp("Optional description"),
				}, []string{"loanId", "entryType", "amount"}),
				Annotations: &ToolAnnotations{Title: "Add Loan Entry"},
			},
			handler: s.toolAddLoanEntry,
		},
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "delete_loan_entry",
				Description: "Delete an entry from a loan.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"loanId":  strProp("Loan ID"),
					"entryId": strProp("Entry ID"),
				}, []string{"loanId", "entryId"}),
				Annotations: &ToolAnnotations{Title: "Delete Loan Entry", DestructiveHint: true},
			},
			handler: s.toolDeleteLoanEntry,
		},

		// --- Categories, Group Settings, Activity & Digest (5 tools) ---
		{
			minRole: models.RoleEditor,
			def: ToolDefinition{
				Name:        "manage_categories",
				Description: "Create, rename, or delete a group category.",
				InputSchema: objSchemaReq(map[string]interface{}{
					"action":     strProp("create, rename, or delete"),
					"categoryId": strProp("Category ID (required for rename/delete)"),
					"name":       strProp("Category name (required for create/rename)"),
					"type":       strProp("INCOME or EXPENSE (required for create)"),
				}, []string{"action"}),
				Annotations: &ToolAnnotations{Title: "Manage Categories", DestructiveHint: true},
			},
			handler: s.toolManageCategories,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_group_info",
				Description: "Get active group metadata, members with roles, and sharing/cutoff settings.",
				InputSchema: objSchema(map[string]interface{}{}),
				Annotations: &ToolAnnotations{Title: "Get Group Info", ReadOnlyHint: true},
			},
			handler: s.toolGetGroupInfo,
		},
		{
			minRole: models.RoleOwner,
			def: ToolDefinition{
				Name:        "update_group_settings",
				Description: "Update group sharing settings (shareCredit, shareLoans, shareAnnual) or billing cycleCutoffDay (OWNER only).",
				InputSchema: objSchema(map[string]interface{}{
					"shareCredit":    boolProp("Share credit cards across members"),
					"shareLoans":     boolProp("Share loans across members"),
					"shareAnnual":    boolProp("Share annual analytics across members"),
					"cycleCutoffDay": intProp("Billing cycle cutoff day 1-31"),
				}),
				Annotations: &ToolAnnotations{Title: "Update Group Settings", DestructiveHint: true},
			},
			handler: s.toolUpdateGroupSettings,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_activity_feed",
				Description: "Get recent group audit activity entries.",
				InputSchema: objSchema(map[string]interface{}{
					"limit": intProp("Max entries (default 15, max 50)"),
				}),
				Annotations: &ToolAnnotations{Title: "Get Activity Feed", ReadOnlyHint: true},
			},
			handler: s.toolGetActivityFeed,
		},
		{
			minRole: models.RoleViewer,
			def: ToolDefinition{
				Name:        "get_upcoming_dues_digest",
				Description: "Get upcoming credit card and loan dues within N days, high credit utilization alerts, and current month spending pace.",
				InputSchema: objSchema(map[string]interface{}{
					"daysAhead": intProp("Days ahead to inspect for upcoming dues (default 3)"),
					"refDate":   strProp("Optional reference date YYYY-MM-DD (defaults to today in Bangkok)"),
				}),
				Annotations: &ToolAnnotations{Title: "Get Upcoming Dues Digest", ReadOnlyHint: true},
			},
			handler: s.toolGetUpcomingDuesDigest,
		},
	}
}

func (s *OpsService) creditScopedUser(ctx context.Context, actor *models.ActorContext) string {
	if s.groupRepo == nil {
		return ""
	}
	settings, err := s.groupRepo.GetGroupSettings(ctx, actor.GroupID)
	if err == nil && !settings.ShareCredit {
		return actor.UserID
	}
	return ""
}

func (s *OpsService) loanScopedUser(ctx context.Context, actor *models.ActorContext) string {
	if s.groupRepo == nil {
		return ""
	}
	settings, err := s.groupRepo.GetGroupSettings(ctx, actor.GroupID)
	if err == nil && !settings.ShareLoans {
		return actor.UserID
	}
	return ""
}

func sanitizeCreditDetail(d models.CreditAccountDetail) models.CreditAccountDetail {
	for i := range d.Transactions {
		d.Transactions[i].ReceiptImage = nil
	}
	return d
}

func validateStatementSnapshotInput(date *string, balance, minimum *float64, due *string, clear bool) error {
	count := 0
	for _, present := range []bool{date != nil, balance != nil, minimum != nil, due != nil} {
		if present {
			count++
		}
	}
	if clear && count > 0 {
		return errors.New("clearStatement cannot be combined with statement fields")
	}
	if count == 0 {
		return nil
	}
	if count != 4 {
		return errors.New("all four statement fields (statementDate, statementBalance, statementMinimumDue, statementDueDate) are required together")
	}
	stmtDate, err := time.Parse("2006-01-02", *date)
	if err != nil || stmtDate.Format("2006-01-02") != *date {
		return errors.New("statementDate must be a valid YYYY-MM-DD date")
	}
	dueDate, err := time.Parse("2006-01-02", *due)
	if err != nil || dueDate.Format("2006-01-02") != *due || dueDate.Before(stmtDate) {
		return errors.New("statementDueDate must be a valid YYYY-MM-DD date on or after statementDate")
	}
	if math.IsNaN(*balance) || math.IsInf(*balance, 0) || *balance < 0 ||
		math.IsNaN(*minimum) || math.IsInf(*minimum, 0) || *minimum < 0 || *minimum > *balance {
		return errors.New("statement amounts must be finite and nonnegative, with minimum no greater than balance")
	}
	return nil
}

func (s *Server) buildCreditDetailForAccount(ctx context.Context, acc models.CreditAccount) models.CreditAccountDetail {
	insts, _ := s.ops.creditRepo.ListInstallments(ctx, acc.ID)
	txs, _ := s.ops.creditRepo.ListTransactions(ctx, acc.ID)
	return sanitizeCreditDetail(handlers.ComputeAccountDetailPublic(acc, insts, txs))
}

func (s *Server) toolListCreditAccounts(ctx context.Context, actor *models.ActorContext, _ json.RawMessage) (interface{}, error) {
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	accounts, err := s.ops.creditRepo.ListAccountsByGroup(ctx, actor.GroupID, scopedUser)
	if err != nil {
		return nil, err
	}

	accountIDs := make([]string, len(accounts))
	for i, acc := range accounts {
		accountIDs[i] = acc.ID
	}
	instsMap, _ := s.ops.creditRepo.ListInstallmentsByAccountIDs(ctx, accountIDs)
	txsMap, _ := s.ops.creditRepo.ListTransactionsByAccountIDs(ctx, accountIDs)

	details := make([]models.CreditAccountDetail, 0, len(accounts))
	var summary models.CreditDashboardSummary
	summary.TotalAccounts = len(accounts)
	for _, acc := range accounts {
		detail := sanitizeCreditDetail(handlers.ComputeAccountDetailPublic(acc, instsMap[acc.ID], txsMap[acc.ID]))
		details = append(details, detail)
		if acc.Status == models.CreditStatusActive {
			summary.ActiveAccounts++
			summary.TotalCreditLimit += acc.CreditLimit
			summary.TotalCurrentBalance += acc.CurrentBalance
			summary.TotalAvailableCredit += detail.AvailableCredit
			summary.TotalEstimatedDue += detail.TotalDueThisMonth
			summary.TotalNextCycleOutstanding += detail.NextCycleEstimatedStatement
			summary.TotalNextCycleEstimatedDue += detail.NextCycleEstimatedMin
		}
	}

	return map[string]interface{}{
		"accounts": details,
		"summary":  summary,
	}, nil
}

func (s *Server) toolGetCreditAccountDetail(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID   string `json:"accountId"`
		AccountName string `json:"accountName"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)

	var acc *models.CreditAccount
	if strings.TrimSpace(args.AccountID) != "" {
		found, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
		if err != nil {
			return nil, err
		}
		acc = found
	} else if strings.TrimSpace(args.AccountName) != "" {
		accounts, err := s.ops.creditRepo.ListAccountsByGroup(ctx, actor.GroupID, scopedUser)
		if err != nil {
			return nil, err
		}
		q := normalizeTextToken(args.AccountName)
		for i := range accounts {
			if normalizeTextToken(accounts[i].Name) == q || strings.Contains(normalizeTextToken(accounts[i].Name+" "+accounts[i].Bank), q) {
				acc = &accounts[i]
				break
			}
		}
	} else {
		return nil, errors.New("accountId or accountName is required")
	}

	if acc == nil {
		return nil, errors.New("credit account not found")
	}
	return s.buildCreditDetailForAccount(ctx, *acc), nil
}

func (s *Server) toolCreateCreditAccount(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.CreateCreditAccountRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	req.Type = models.CreditAccountType(strings.ToUpper(strings.TrimSpace(string(req.Type))))
	switch req.Type {
	case models.CreditAccountCreditCard, models.CreditAccountCashCard, models.CreditAccountPersonalLoan:
	default:
		return nil, errors.New("type must be CREDIT_CARD, CASH_CARD, or PERSONAL_LOAN")
	}
	if err := validateStatementSnapshotInput(req.StatementDate, req.StatementBalance, req.StatementMinimumDue, req.StatementDueDate, false); err != nil {
		return nil, err
	}

	calcMode := models.CalcModeBalancePercent
	if req.MinPaymentCalcMode != nil && *req.MinPaymentCalcMode != "" {
		calcMode = *req.MinPaymentCalcMode
	}

	acc := models.CreditAccount{
		Name:                req.Name,
		Type:                req.Type,
		Bank:                strings.TrimSpace(req.Bank),
		CreditLimit:         req.CreditLimit,
		CurrentBalance:      req.CurrentBalance,
		StatementDay:        req.StatementDay,
		PaymentDueDay:       req.PaymentDueDay,
		StatementDate:       req.StatementDate,
		StatementBalance:    req.StatementBalance,
		StatementMinimumDue: req.StatementMinimumDue,
		StatementDueDate:    req.StatementDueDate,
		InterestRate:        req.InterestRate,
		MinPaymentRate:      req.MinPaymentRate,
		MinPaymentFloor:     req.MinPaymentFloor,
		MinPaymentCalcMode:  calcMode,
		Notes:               strings.TrimSpace(req.Notes),
	}
	if err := s.ops.creditRepo.CreateAccount(ctx, &acc, actor.UserID, actor.GroupID); err != nil {
		return nil, err
	}
	return sanitizeCreditDetail(handlers.ComputeAccountDetailPublic(acc, nil, nil)), nil
}

func (s *Server) toolUpdateCreditAccount(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID string `json:"accountId"`
		models.UpdateCreditAccountRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" {
		return nil, errors.New("accountId is required")
	}
	if err := validateStatementSnapshotInput(args.StatementDate, args.StatementBalance, args.StatementMinimumDue, args.StatementDueDate, args.ClearStatement); err != nil {
		return nil, err
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	if err := s.ops.creditRepo.UpdateAccount(ctx, args.AccountID, actor.GroupID, args.UpdateCreditAccountRequest, scopedUser); err != nil {
		return nil, err
	}
	acc, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	if err != nil || acc == nil {
		return nil, errors.New("credit account not found")
	}
	return s.buildCreditDetailForAccount(ctx, *acc), nil
}

func (s *Server) toolDeleteCreditAccount(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID string `json:"accountId"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" {
		return nil, errors.New("accountId is required")
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	if err := s.ops.creditRepo.DeleteAccount(ctx, args.AccountID, actor.GroupID, scopedUser); err != nil {
		return nil, err
	}
	return map[string]interface{}{"deleted": true, "accountId": args.AccountID}, nil
}

func (s *Server) toolReconcileCreditAccount(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID        string                        `json:"accountId"`
		AsOfDate         string                        `json:"asOfDate"`
		PrincipalBalance *float64                      `json:"principalBalance"`
		InterestBalance  *float64                      `json:"interestBalance"`
		FeeBalance       *float64                      `json:"feeBalance"`
		Note             string                        `json:"note"`
		CreditLimitBasis *models.CreditLimitBasis      `json:"creditLimitBasis"`
		AllocationOrder  *models.CreditAllocationOrder `json:"allocationOrder"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" || args.AsOfDate == "" || args.PrincipalBalance == nil || args.InterestBalance == nil || args.FeeBalance == nil {
		return nil, errors.New("accountId, asOfDate, principalBalance, interestBalance, and feeBalance are required")
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	req := models.ReconcileCreditAccountRequest{
		AsOfDate:         args.AsOfDate,
		PrincipalBalance: *args.PrincipalBalance,
		InterestBalance:  *args.InterestBalance,
		FeeBalance:       *args.FeeBalance,
		Note:             args.Note,
		CreditLimitBasis: args.CreditLimitBasis,
		AllocationOrder:  args.AllocationOrder,
	}
	if err := s.ops.creditRepo.ReconcileAccount(ctx, args.AccountID, actor.GroupID, req, scopedUser); err != nil {
		return nil, err
	}
	acc, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	if err != nil || acc == nil {
		return nil, errors.New("credit account not found")
	}
	return s.buildCreditDetailForAccount(ctx, *acc), nil
}

func (s *Server) toolAddCreditTransaction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID string `json:"accountId"`
		models.CreateCreditTxRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" {
		return nil, errors.New("accountId is required")
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	acc, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	if err != nil || acc == nil {
		return nil, errors.New("credit account not found")
	}
	args.Type = models.CreditTxType(strings.ToUpper(strings.TrimSpace(string(args.Type))))
	if args.Type != models.CreditTxCharge && args.Type != models.CreditTxPayment {
		return nil, errors.New("type must be CHARGE or PAYMENT")
	}
	if args.Amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if strings.TrimSpace(args.Date) == "" {
		args.Date = time.Now().In(bangkokLoc).Format("2006-01-02")
	}

	tx := models.CreditTransaction{
		AccountID:        args.AccountID,
		Type:             args.Type,
		Amount:           args.Amount,
		Date:             args.Date,
		Description:      strings.TrimSpace(args.Description),
		PaymentType:      args.PaymentType,
		InstallmentID:    args.InstallmentID,
		PrincipalAmount:  args.PrincipalAmount,
		InterestAmount:   args.InterestAmount,
		FeeAmount:        args.FeeAmount,
		AllocationSource: args.AllocationSource,
	}
	if err := s.ops.creditRepo.AddTransaction(ctx, &tx, args.AccountID); err != nil {
		return nil, err
	}
	acc, _ = s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	return s.buildCreditDetailForAccount(ctx, *acc), nil
}

func (s *Server) toolDeleteCreditTransaction(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		AccountID     string `json:"accountId"`
		TransactionID string `json:"transactionId"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" || args.TransactionID == "" {
		return nil, errors.New("accountId and transactionId are required")
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	acc, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	if err != nil || acc == nil {
		return nil, errors.New("credit account not found")
	}
	if err := s.ops.creditRepo.DeleteTransaction(ctx, args.TransactionID, args.AccountID); err != nil {
		return nil, err
	}
	acc, _ = s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	return s.buildCreditDetailForAccount(ctx, *acc), nil
}

func (s *Server) toolManageCreditInstallment(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Action           string                    `json:"action"`
		AccountID        string                    `json:"accountId"`
		InstallmentID    string                    `json:"installmentId"`
		ItemName         *string                   `json:"itemName"`
		TotalAmount      *float64                  `json:"totalAmount"`
		MonthlyAmount    *float64                  `json:"monthlyAmount"`
		TotalTerms       *int                      `json:"totalTerms"`
		PaidTerms        *int                      `json:"paidTerms"`
		StartDate        string                    `json:"startDate"`
		EndDate          *string                   `json:"endDate"`
		InterestRate     *float64                  `json:"interestRate"`
		InterestType     *string                   `json:"interestType"`
		RemainingBalance *float64                  `json:"remainingBalance"`
		Status           *models.InstallmentStatus `json:"status"`
		SettlementDate   string                    `json:"settlementDate"`
		Note             string                    `json:"note"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.AccountID == "" {
		return nil, errors.New("accountId is required")
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	acc, err := s.ops.creditRepo.GetAccountByID(ctx, args.AccountID, actor.GroupID, scopedUser)
	if err != nil || acc == nil {
		return nil, errors.New("credit account not found")
	}

	switch strings.ToLower(strings.TrimSpace(args.Action)) {
	case "add":
		if args.ItemName == nil || strings.TrimSpace(*args.ItemName) == "" || args.TotalAmount == nil || *args.TotalAmount <= 0 || args.MonthlyAmount == nil || *args.MonthlyAmount <= 0 || args.TotalTerms == nil || *args.TotalTerms <= 0 {
			return nil, errors.New("itemName, positive totalAmount, monthlyAmount, and totalTerms are required for add")
		}
		startDate := strings.TrimSpace(args.StartDate)
		if startDate == "" {
			startDate = time.Now().In(bangkokLoc).Format("2006-01-02")
		}
		paidTerms := 0
		if args.PaidTerms != nil {
			paidTerms = *args.PaidTerms
		}
		inst := models.CreditInstallment{
			AccountID:     args.AccountID,
			ItemName:      strings.TrimSpace(*args.ItemName),
			TotalAmount:   *args.TotalAmount,
			MonthlyAmount: *args.MonthlyAmount,
			TotalTerms:    *args.TotalTerms,
			PaidTerms:     paidTerms,
			StartDate:     startDate,
			EndDate:       args.EndDate,
			Notes:         strings.TrimSpace(args.Note),
		}
		if args.InterestRate != nil {
			inst.InterestRate = *args.InterestRate
		}
		if args.InterestType != nil {
			inst.InterestType = *args.InterestType
		}
		if args.RemainingBalance != nil {
			inst.RemainingBalance = *args.RemainingBalance
		}
		if err := s.ops.creditRepo.AddInstallment(ctx, &inst, args.AccountID); err != nil {
			return nil, err
		}
		return inst, nil

	case "update":
		if args.InstallmentID == "" {
			return nil, errors.New("installmentId is required for update")
		}
		req := models.UpdateCreditInstallmentRequest{
			ItemName:         args.ItemName,
			TotalAmount:      args.TotalAmount,
			MonthlyAmount:    args.MonthlyAmount,
			TotalTerms:       args.TotalTerms,
			PaidTerms:        args.PaidTerms,
			InterestRate:     args.InterestRate,
			InterestType:     args.InterestType,
			RemainingBalance: args.RemainingBalance,
			EndDate:          args.EndDate,
			Status:           args.Status,
		}
		if args.Note != "" {
			n := strings.TrimSpace(args.Note)
			req.Notes = &n
		}
		if err := s.ops.creditRepo.UpdateInstallment(ctx, args.InstallmentID, args.AccountID, req); err != nil {
			return nil, err
		}
		return map[string]interface{}{"updated": true, "installmentId": args.InstallmentID}, nil

	case "settle_early":
		if args.InstallmentID == "" {
			return nil, errors.New("installmentId is required for settle_early")
		}
		sDate := strings.TrimSpace(args.SettlementDate)
		if sDate == "" {
			sDate = time.Now().In(bangkokLoc).Format("2006-01-02")
		}
		if err := s.ops.creditRepo.SettleInstallmentEarly(ctx, args.InstallmentID, args.AccountID, models.SettleCreditInstallmentRequest{
			SettlementDate: sDate,
			Note:           strings.TrimSpace(args.Note),
		}); err != nil {
			return nil, err
		}
		return map[string]interface{}{"settledEarly": true, "installmentId": args.InstallmentID, "settlementDate": sDate}, nil

	case "delete":
		if args.InstallmentID == "" {
			return nil, errors.New("installmentId is required for delete")
		}
		if err := s.ops.creditRepo.DeleteInstallment(ctx, args.InstallmentID, args.AccountID); err != nil {
			return nil, err
		}
		return map[string]interface{}{"deleted": true, "installmentId": args.InstallmentID}, nil

	default:
		return nil, errors.New("action must be add, update, settle_early, or delete")
	}
}

// --- Loans ---

func computeLoanDetailPure(loan models.Loan, entries []models.LoanEntry) models.LoanDetail {
	var totalWithdrawn, totalDeposited, totalInstallments float64
	cleanEntries := make([]models.LoanEntry, 0, len(entries))
	for _, e := range entries {
		switch e.EntryType {
		case models.EntryWithdrawal:
			totalWithdrawn += e.Amount
		case models.EntryDeposit:
			totalDeposited += e.Amount
		case models.EntryInstallment:
			totalInstallments += e.Amount
		}
		e.ReceiptImage = nil
		cleanEntries = append(cleanEntries, e)
	}
	var outstanding float64
	if loan.Type == models.LoanBorrow {
		outstanding = loan.Principal - totalInstallments
	} else {
		outstanding = loan.Principal - totalDeposited
	}
	if outstanding < 0 {
		outstanding = 0
	}
	var progress float64
	if loan.Principal > 0 {
		progress = ((loan.Principal - outstanding) / loan.Principal) * 100
	}
	return models.LoanDetail{
		Loan:              loan,
		Entries:           cleanEntries,
		TotalWithdrawn:    totalWithdrawn,
		TotalDeposited:    totalDeposited,
		TotalInstallments: totalInstallments,
		Outstanding:       outstanding,
		ProgressPercent:   progress,
	}
}

func (s *Server) toolListLoans(ctx context.Context, actor *models.ActorContext, _ json.RawMessage) (interface{}, error) {
	scopedUser := s.ops.loanScopedUser(ctx, actor)
	loans, err := s.ops.loanRepo.ListByGroup(ctx, actor.GroupID, scopedUser)
	if err != nil {
		return nil, err
	}
	loanIDs := make([]string, len(loans))
	for i, l := range loans {
		loanIDs[i] = l.ID
	}
	entriesMap, _ := s.ops.loanRepo.ListEntriesByLoanIDs(ctx, loanIDs)
	details := make([]models.LoanDetail, 0, len(loans))
	for _, l := range loans {
		details = append(details, computeLoanDetailPure(l, entriesMap[l.ID]))
	}
	return map[string]interface{}{"count": len(details), "loans": details}, nil
}

func (s *Server) toolGetLoanDetail(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		LoanID   string `json:"loanId"`
		LoanName string `json:"loanName"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	scopedUser := s.ops.loanScopedUser(ctx, actor)

	var found *models.Loan
	if strings.TrimSpace(args.LoanID) != "" {
		l, err := s.ops.loanRepo.GetByID(ctx, args.LoanID, actor.GroupID, scopedUser)
		if err != nil {
			return nil, err
		}
		found = l
	} else if strings.TrimSpace(args.LoanName) != "" {
		loans, err := s.ops.loanRepo.ListByGroup(ctx, actor.GroupID, scopedUser)
		if err != nil {
			return nil, err
		}
		q := normalizeTextToken(args.LoanName)
		for i := range loans {
			if normalizeTextToken(loans[i].Name) == q || strings.Contains(normalizeTextToken(loans[i].Name+" "+loans[i].Counterparty), q) {
				found = &loans[i]
				break
			}
		}
	} else {
		return nil, errors.New("loanId or loanName is required")
	}

	if found == nil {
		return nil, errors.New("loan not found")
	}
	entries, _ := s.ops.loanRepo.ListEntries(ctx, found.ID)
	return computeLoanDetailPure(*found, entries), nil
}

func (s *Server) toolCreateLoan(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.CreateLoanRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	req.Type = models.LoanType(strings.ToUpper(strings.TrimSpace(string(req.Type))))
	if req.Type != models.LoanBorrow && req.Type != models.LoanLend {
		return nil, errors.New("type must be BORROW or LEND")
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Counterparty) == "" || req.Principal <= 0 {
		return nil, errors.New("name, counterparty, and positive principal are required")
	}
	if strings.TrimSpace(req.StartDate) == "" {
		req.StartDate = time.Now().In(bangkokLoc).Format("2006-01-02")
	}
	loan := &models.Loan{
		Type:              req.Type,
		Name:              strings.TrimSpace(req.Name),
		Counterparty:      strings.TrimSpace(req.Counterparty),
		Principal:         req.Principal,
		TermMonths:        req.TermMonths,
		InstallmentAmount: req.InstallmentAmount,
		PaymentDay:        req.PaymentDay,
		InterestRate:      req.InterestRate,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		Notes:             strings.TrimSpace(req.Notes),
	}
	if err := s.ops.loanRepo.Create(ctx, loan, actor.UserID, actor.GroupID); err != nil {
		return nil, err
	}
	return computeLoanDetailPure(*loan, nil), nil
}

func (s *Server) toolUpdateLoan(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		LoanID string `json:"loanId"`
		models.UpdateLoanRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.LoanID == "" {
		return nil, errors.New("loanId is required")
	}
	scopedUser := s.ops.loanScopedUser(ctx, actor)
	if err := s.ops.loanRepo.Update(ctx, args.LoanID, actor.GroupID, args.UpdateLoanRequest, scopedUser); err != nil {
		return nil, err
	}
	loan, err := s.ops.loanRepo.GetByID(ctx, args.LoanID, actor.GroupID, scopedUser)
	if err != nil || loan == nil {
		return nil, errors.New("loan not found")
	}
	entries, _ := s.ops.loanRepo.ListEntries(ctx, loan.ID)
	return computeLoanDetailPure(*loan, entries), nil
}

func (s *Server) toolDeleteLoan(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		LoanID string `json:"loanId"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.LoanID == "" {
		return nil, errors.New("loanId is required")
	}
	scopedUser := s.ops.loanScopedUser(ctx, actor)
	if err := s.ops.loanRepo.Delete(ctx, args.LoanID, actor.GroupID, scopedUser); err != nil {
		return nil, err
	}
	return map[string]interface{}{"deleted": true, "loanId": args.LoanID}, nil
}

func (s *Server) toolAddLoanEntry(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		LoanID string `json:"loanId"`
		models.CreateLoanEntryRequest
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.LoanID == "" {
		return nil, errors.New("loanId is required")
	}
	scopedUser := s.ops.loanScopedUser(ctx, actor)
	loan, err := s.ops.loanRepo.GetByID(ctx, args.LoanID, actor.GroupID, scopedUser)
	if err != nil || loan == nil {
		return nil, errors.New("loan not found")
	}
	args.EntryType = models.LoanEntryType(strings.ToUpper(strings.TrimSpace(string(args.EntryType))))
	switch args.EntryType {
	case models.EntryWithdrawal, models.EntryDeposit, models.EntryInstallment:
	default:
		return nil, errors.New("entryType must be WITHDRAWAL, DEPOSIT, or INSTALLMENT")
	}
	if args.Amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if strings.TrimSpace(args.Date) == "" {
		args.Date = time.Now().In(bangkokLoc).Format("2006-01-02")
	}
	entry := &models.LoanEntry{
		LoanID:      args.LoanID,
		EntryType:   args.EntryType,
		Amount:      args.Amount,
		Date:        args.Date,
		Description: strings.TrimSpace(args.Description),
	}
	if err := s.ops.loanRepo.AddEntry(ctx, entry); err != nil {
		return nil, err
	}
	entries, _ := s.ops.loanRepo.ListEntries(ctx, loan.ID)
	return computeLoanDetailPure(*loan, entries), nil
}

func (s *Server) toolDeleteLoanEntry(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		LoanID  string `json:"loanId"`
		EntryID string `json:"entryId"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.LoanID == "" || args.EntryID == "" {
		return nil, errors.New("loanId and entryId are required")
	}
	scopedUser := s.ops.loanScopedUser(ctx, actor)
	loan, err := s.ops.loanRepo.GetByID(ctx, args.LoanID, actor.GroupID, scopedUser)
	if err != nil || loan == nil {
		return nil, errors.New("loan not found")
	}
	if err := s.ops.loanRepo.DeleteEntry(ctx, args.EntryID); err != nil {
		return nil, err
	}
	entries, _ := s.ops.loanRepo.ListEntries(ctx, loan.ID)
	return computeLoanDetailPure(*loan, entries), nil
}

// --- Categories, Group Settings, Activity & Digest ---

func (s *Server) toolManageCategories(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Action     string                 `json:"action"`
		CategoryID string                 `json:"categoryId"`
		Name       string                 `json:"name"`
		Type       models.TransactionType `json:"type"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(args.Action)) {
	case "create":
		name := strings.TrimSpace(args.Name)
		catType := models.TransactionType(strings.ToUpper(strings.TrimSpace(string(args.Type))))
		if name == "" || (catType != models.TypeIncome && catType != models.TypeExpense) {
			return nil, errors.New("name and type (INCOME/EXPENSE) are required for create")
		}
		cat, err := s.ops.catRepo.Create(ctx, models.CreateCategoryRequest{Name: name, Type: catType}, actor.UserID, actor.GroupID)
		if err != nil {
			return nil, err
		}
		s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "CREATE_CATEGORY", "category", cat.ID, fmt.Sprintf(`{"name":"%s","type":"%s"}`, cat.Name, cat.Type))
		return cat, nil

	case "rename":
		name := strings.TrimSpace(args.Name)
		if args.CategoryID == "" || name == "" {
			return nil, errors.New("categoryId and name are required for rename")
		}
		existing, err := s.ops.catRepo.GetByID(ctx, args.CategoryID, actor.UserID, actor.GroupID)
		if err != nil || existing == nil {
			return nil, errors.New("category not found")
		}
		if existing.GroupID == nil {
			return nil, errors.New("global default categories cannot be renamed")
		}
		updated, err := s.ops.catRepo.Update(ctx, args.CategoryID, actor.UserID, actor.GroupID, models.UpdateCategoryRequest{Name: name})
		if err != nil {
			return nil, err
		}
		s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "UPDATE_CATEGORY", "category", updated.ID, fmt.Sprintf(`{"name":"%s"}`, updated.Name))
		return updated, nil

	case "delete":
		if args.CategoryID == "" {
			return nil, errors.New("categoryId is required for delete")
		}
		existing, err := s.ops.catRepo.GetByID(ctx, args.CategoryID, actor.UserID, actor.GroupID)
		if err != nil || existing == nil {
			return nil, errors.New("category not found")
		}
		if existing.GroupID == nil {
			return nil, errors.New("global default categories cannot be deleted")
		}
		inUse, err := s.ops.catRepo.IsCategoryInUse(ctx, existing.Name, string(existing.Type), actor.UserID, actor.GroupID)
		if err != nil {
			return nil, err
		}
		if inUse {
			return nil, errors.New("cannot delete category: it is used by existing transactions")
		}
		if err := s.ops.catRepo.Delete(ctx, args.CategoryID, actor.UserID, actor.GroupID); err != nil {
			return nil, err
		}
		s.ops.logActivity(ctx, actor.GroupID, actor.UserID, "DELETE_CATEGORY", "category", args.CategoryID, fmt.Sprintf(`{"name":"%s"}`, existing.Name))
		return map[string]interface{}{"deleted": true, "categoryId": args.CategoryID, "name": existing.Name}, nil

	default:
		return nil, errors.New("action must be create, rename, or delete")
	}
}

func (s *Server) toolGetGroupInfo(ctx context.Context, actor *models.ActorContext, _ json.RawMessage) (interface{}, error) {
	info, err := s.ops.groupRepo.GetGroupInfo(ctx, actor.GroupID, actor.UserID)
	if err != nil {
		return nil, err
	}
	settings, err := s.ops.groupRepo.GetGroupSettings(ctx, actor.GroupID)
	if err == nil {
		info.Settings = settings
	}
	return info, nil
}

func (s *Server) toolUpdateGroupSettings(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var req models.UpdateGroupSettingsRequest
	if err := json.Unmarshal(rawArgs, &req); err != nil {
		return nil, err
	}
	current, err := s.ops.groupRepo.GetGroupSettings(ctx, actor.GroupID)
	if err != nil {
		return nil, err
	}
	if req.ShareCredit != nil {
		current.ShareCredit = *req.ShareCredit
	}
	if req.ShareLoans != nil {
		current.ShareLoans = *req.ShareLoans
	}
	if req.ShareAnnual != nil {
		current.ShareAnnual = *req.ShareAnnual
	}
	if req.CycleCutoffDay != nil {
		if *req.CycleCutoffDay < 1 || *req.CycleCutoffDay > 31 {
			return nil, errors.New("cycleCutoffDay must be between 1 and 31")
		}
		current.CycleCutoffDay = *req.CycleCutoffDay
	}
	if err := s.ops.groupRepo.UpdateGroupSettings(ctx, actor.GroupID, current); err != nil {
		return nil, err
	}
	return current, nil
}

func (s *Server) toolGetActivityFeed(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		Limit int `json:"limit"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	limit := args.Limit
	if limit <= 0 || limit > 50 {
		limit = 15
	}
	entries, err := s.ops.activityRepo.GetRecentByGroup(ctx, actor.GroupID, limit)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"count": len(entries), "entries": entries}, nil
}

func (s *Server) toolGetUpcomingDuesDigest(ctx context.Context, actor *models.ActorContext, rawArgs json.RawMessage) (interface{}, error) {
	var args struct {
		DaysAhead int    `json:"daysAhead"`
		RefDate   string `json:"refDate"`
	}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &args)
	}
	daysAhead := args.DaysAhead
	if daysAhead <= 0 {
		daysAhead = 3
	}
	ref := time.Now().In(bangkokLoc)
	if strings.TrimSpace(args.RefDate) != "" {
		if parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(args.RefDate), bangkokLoc); err == nil {
			ref = parsed
		} else {
			return nil, errors.New("refDate must be YYYY-MM-DD")
		}
	}
	scopedUser := s.ops.creditScopedUser(ctx, actor)
	return s.ops.BuildGroupDigest(ctx, actor.GroupID, actor.GroupName, scopedUser, daysAhead, ref)
}
