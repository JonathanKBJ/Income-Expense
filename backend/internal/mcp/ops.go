package mcp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"

	"github.com/google/uuid"
)

var bangkokLoc = time.FixedZone("Asia/Bangkok", 7*60*60)

// OpsService implements shared MCP & Telegram business operations using the existing repositories.
type OpsService struct {
	txRepo       *repository.TransactionRepository
	catRepo      *repository.CategoryRepository
	groupRepo    *repository.GroupRepository
	creditRepo   *repository.CreditRepository
	loanRepo     *repository.LoanRepository
	telegramRepo *repository.TelegramRepository
	mcpRepo      *repository.MCPRepository
	activityRepo *repository.ActivityLogRepository
}

// NewOpsService creates a new OpsService.
func NewOpsService(
	txRepo *repository.TransactionRepository,
	catRepo *repository.CategoryRepository,
	groupRepo *repository.GroupRepository,
	creditRepo *repository.CreditRepository,
	loanRepo *repository.LoanRepository,
	telegramRepo *repository.TelegramRepository,
	mcpRepo *repository.MCPRepository,
	activityRepo *repository.ActivityLogRepository,
) *OpsService {
	return &OpsService{
		txRepo:       txRepo,
		catRepo:      catRepo,
		groupRepo:    groupRepo,
		creditRepo:   creditRepo,
		loanRepo:     loanRepo,
		telegramRepo: telegramRepo,
		mcpRepo:      mcpRepo,
		activityRepo: activityRepo,
	}
}

// NormalizePayeeName strips common Thai/English titles, company markers, spaces, and punctuation
// so slip payee names match consistently across transfers.
func NormalizePayeeName(s string) string {
	n := strings.ToLower(strings.TrimSpace(s))
	if n == "" {
		return ""
	}
	prefixes := []string{
		"นางสาว", "น.ส.", "นาย", "นาง", "คุณ",
		"บริษัท", "บจก.", "บมจ.", "หจก.", "จำกัด", "(มหาชน)",
		"mr.", "mrs.", "ms.", "miss", "co.,ltd.", "co.,ltd", "ltd.",
	}
	for _, p := range prefixes {
		n = strings.ReplaceAll(n, p, "")
	}
	replacer := strings.NewReplacer(" ", "", "\t", "", "\n", "", "-", "", "_", "", ".", "", "/", "", ",", "", "(", "", ")", "")
	return replacer.Replace(n)
}

func normalizeTextToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer(" ", "", "-", "", "_", "", ".", "", "/", "", "(", "", ")", "")
	return replacer.Replace(s)
}

func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
}

func shiftDateByMonths(dateStr string, monthDiff, fallbackYear, fallbackMonth int) string {
	parsed, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Sprintf("%04d-%02d-01", fallbackYear, fallbackMonth)
	}
	totalMonths := parsed.Year()*12 + (int(parsed.Month()) - 1) + monthDiff
	newYear := totalMonths / 12
	rem := totalMonths % 12
	if rem < 0 {
		rem += 12
		newYear--
	}
	newMonth := rem + 1
	day := parsed.Day()
	if maxDay := daysInMonth(newYear, newMonth); day > maxDay {
		day = maxDay
	}
	return fmt.Sprintf("%04d-%02d-%02d", newYear, newMonth, day)
}

// CloneMonth copies transactions from source month/year to target month/year with duplicate detection
// and optional credit/loan due synchronization.
func (s *OpsService) CloneMonth(ctx context.Context, actor *models.ActorContext, req models.CloneMonthRequest) (*models.CloneMonthResult, error) {
	if req.SourceMonth < 1 || req.SourceMonth > 12 || req.TargetMonth < 1 || req.TargetMonth > 12 {
		return nil, errors.New("sourceMonth and targetMonth must be between 1 and 12")
	}
	if req.SourceYear < 2000 || req.SourceYear > 2100 || req.TargetYear < 2000 || req.TargetYear > 2100 {
		return nil, errors.New("sourceYear and targetYear must be between 2000 and 2100")
	}

	targetGroupID := actor.GroupID
	if strings.TrimSpace(req.TargetGroupID) != "" && req.TargetGroupID != actor.GroupID {
		role, err := s.groupRepo.GetMemberRole(ctx, req.TargetGroupID, actor.UserID)
		if err != nil {
			return nil, errors.New("targetGroupId not accessible")
		}
		if roleRank[role] < roleRank[models.RoleEditor] {
			return nil, errors.New("insufficient permissions in target group")
		}
		targetGroupID = req.TargetGroupID
	}

	skipDup := true
	if req.SkipDuplicates != nil {
		skipDup = *req.SkipDuplicates
	}

	srcRes, err := s.txRepo.GetByMonthYear(ctx, req.SourceMonth, req.SourceYear, actor.GroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to load source month: %w", err)
	}
	dstRes, err := s.txRepo.GetByMonthYear(ctx, req.TargetMonth, req.TargetYear, targetGroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to load target month: %w", err)
	}

	typeSet := make(map[string]bool)
	for _, t := range req.Types {
		if trimmed := strings.ToUpper(strings.TrimSpace(t)); trimmed != "" {
			typeSet[trimmed] = true
		}
	}
	catSet := make(map[string]bool)
	for _, c := range req.Categories {
		if trimmed := strings.ToLower(strings.TrimSpace(c)); trimmed != "" {
			catSet[trimmed] = true
		}
	}
	excludeNorm := make([]string, 0, len(req.ExcludeDescriptions))
	for _, ex := range req.ExcludeDescriptions {
		if n := normalizeTextToken(ex); n != "" {
			excludeNorm = append(excludeNorm, n)
		}
	}

	// Build duplicate index on (userId, category, description, amount)
	dupKey := func(userID *string, cat, desc string, amt float64) string {
		uid := ""
		if userID != nil {
			uid = *userID
		}
		return fmt.Sprintf("%s|%s|%s|%.2f", uid, strings.ToLower(strings.TrimSpace(cat)), strings.ToLower(strings.TrimSpace(desc)), amt)
	}
	existingSet := make(map[string]bool)
	for _, d := range dstRes.Transactions {
		existingSet[dupKey(d.UserID, d.Category, d.Description, d.Amount)] = true
	}

	// Optional due lookup map for autoSyncCreditDues
	availMap := make(map[string]models.SyncDueAvailableAccount)
	var availList []models.SyncDueAvailableAccount
	if req.AutoSyncCreditDues {
		availList, _ = s.loadSyncDueAccounts(ctx, targetGroupID)
		for _, a := range availList {
			availMap[a.Type+":"+a.ID] = a
		}
	}

	sourceCycle := fmt.Sprintf("%04d-%02d", req.SourceYear, req.SourceMonth)
	targetCycle := fmt.Sprintf("%04d-%02d", req.TargetYear, req.TargetMonth)
	monthDiff := (req.TargetYear-req.SourceYear)*12 + (req.TargetMonth - req.SourceMonth)

	result := &models.CloneMonthResult{
		DryRun:        req.DryRun,
		SourceCycle:   sourceCycle,
		TargetCycle:   targetCycle,
		TargetGroupID: targetGroupID,
		Items:         make([]models.CloneMonthItemPreview, 0),
	}

	createReqs := make([]models.CreateTransactionRequest, 0)

	for _, tx := range srcRes.Transactions {
		if len(typeSet) > 0 && !typeSet[string(tx.Type)] {
			continue
		}
		if len(catSet) > 0 && !catSet[strings.ToLower(strings.TrimSpace(tx.Category))] {
			continue
		}
		descNorm := normalizeTextToken(tx.Description)
		excluded := false
		for _, ex := range excludeNorm {
			if strings.Contains(descNorm, ex) {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}

		targetDate := shiftDateByMonths(tx.Date, monthDiff, req.TargetYear, req.TargetMonth)

		amount := tx.Amount
		var syncedAmt *float64
		if req.AutoSyncCreditDues && tx.Type == models.TypeExpense {
			var matched *models.SyncDueAvailableAccount
			if tx.CreditAccountID != nil && *tx.CreditAccountID != "" {
				if acc, ok := availMap["CREDIT_ACCOUNT:"+*tx.CreditAccountID]; ok {
					matched = &acc
				}
			} else if tx.LoanID != nil && *tx.LoanID != "" {
				if acc, ok := availMap["LOAN:"+*tx.LoanID]; ok {
					matched = &acc
				}
			} else {
				matched = matchAccountByDescription(tx.Description, availList)
			}
			if matched != nil && matched.DueAmount > 0 && math.Abs(matched.DueAmount-amount) >= 0.01 {
				v := math.Round(matched.DueAmount*100) / 100
				syncedAmt = &v
				amount = v
				result.SyncedCreditCount++
			}
		}

		isDup := existingSet[dupKey(tx.UserID, tx.Category, tx.Description, amount)]
		if skipDup && isDup {
			result.SkippedDuplicates++
			result.Items = append(result.Items, models.CloneMonthItemPreview{
				Type:            tx.Type,
				Category:        tx.Category,
				Description:     tx.Description,
				Amount:          amount,
				Date:            targetDate,
				BillingCycle:    targetCycle,
				CreditAccountID: tx.CreditAccountID,
				LoanID:          tx.LoanID,
				IsDuplicate:     true,
				SyncedAmount:    syncedAmt,
			})
			continue
		}

		uid := ""
		if tx.UserID != nil {
			uid = *tx.UserID
		}
		preview := models.CloneMonthItemPreview{
			Type:            tx.Type,
			Category:        tx.Category,
			Description:     tx.Description,
			Amount:          amount,
			Date:            targetDate,
			BillingCycle:    targetCycle,
			UserID:          uid,
			CreditAccountID: tx.CreditAccountID,
			LoanID:          tx.LoanID,
			IsDuplicate:     isDup,
			SyncedAmount:    syncedAmt,
		}
		result.Items = append(result.Items, preview)

		if tx.Type == models.TypeIncome {
			result.TotalIncome += amount
		} else {
			result.TotalExpense += amount
		}
		result.ClonedCount++

		cycleCopy := targetCycle
		createReq := models.CreateTransactionRequest{
			Type:            tx.Type,
			Category:        tx.Category,
			Description:     tx.Description,
			Amount:          amount,
			Date:            targetDate,
			BillingCycle:    &cycleCopy,
			UserID:          tx.UserID,
			CreditAccountID: tx.CreditAccountID,
			LoanID:          tx.LoanID,
		}
		if tx.Type == models.TypeExpense {
			st := models.StatusPending
			zero := 0.0
			createReq.Status = &st
			createReq.PaidAmount = &zero
		}
		createReqs = append(createReqs, createReq)
	}

	if !req.DryRun && len(createReqs) > 0 {
		if err := s.txRepo.CreateBatch(ctx, createReqs, actor.UserID, actor.UserID, targetGroupID); err != nil {
			return nil, fmt.Errorf("failed to insert cloned transactions: %w", err)
		}
		s.logActivity(ctx, targetGroupID, actor.UserID, "CREATE_TRANSACTION", "transaction", targetCycle,
			fmt.Sprintf(`{"action":"clone_month","source":"%s","target":"%s","count":%d}`, sourceCycle, targetCycle, len(createReqs)))
	}

	return result, nil
}

// BatchUpdateTransactions previews or applies multiple updates/deletes in a single billing month.
func (s *OpsService) BatchUpdateTransactions(ctx context.Context, actor *models.ActorContext, req models.BatchUpdateTransactionsRequest) (*models.BatchUpdateTransactionsResult, error) {
	if req.Month < 1 || req.Month > 12 {
		return nil, errors.New("month must be between 1 and 12")
	}
	if req.Year < 2000 || req.Year > 2100 {
		return nil, errors.New("year must be between 2000 and 2100")
	}
	if len(req.Updates) == 0 {
		return nil, errors.New("updates must not be empty")
	}

	monthRes, err := s.txRepo.GetByMonthYear(ctx, req.Month, req.Year, actor.GroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch transactions for %04d-%02d: %w", req.Year, req.Month, err)
	}

	byID := make(map[string]models.Transaction, len(monthRes.Transactions))
	for _, tx := range monthRes.Transactions {
		byID[tx.ID] = tx
	}

	type resolvedAction struct {
		existing models.Transaction
		item     models.BatchUpdateTransactionItem
		diff     models.BatchUpdateDiffItem
	}

	plan := make([]resolvedAction, 0, len(req.Updates))
	usedIDs := make(map[string]bool)
	result := &models.BatchUpdateTransactionsResult{
		DryRun:  req.DryRun,
		Month:   req.Month,
		Year:    req.Year,
		Changes: make([]models.BatchUpdateDiffItem, 0, len(req.Updates)),
	}

	for _, upd := range req.Updates {
		var target *models.Transaction
		if upd.TransactionID != "" {
			if tx, ok := byID[upd.TransactionID]; ok {
				cp := tx
				target = &cp
			} else {
				// Allow lookup across months if exact ID provided
				tx, gErr := s.txRepo.GetByID(ctx, upd.TransactionID, actor.GroupID)
				if gErr == nil && tx != nil {
					target = tx
				}
			}
			if target == nil {
				return nil, fmt.Errorf("transaction id %q not found in group", upd.TransactionID)
			}
		} else if strings.TrimSpace(upd.MatchDescription) != "" {
			matched, mErr := findSingleTransactionMatch(upd.MatchDescription, monthRes.Transactions)
			if mErr != nil {
				return nil, mErr
			}
			target = matched
		} else {
			return nil, errors.New("each update item must specify transactionId or matchDescription")
		}

		if usedIDs[target.ID] {
			return nil, fmt.Errorf("duplicate update for transaction %q (%s)", target.Description, target.ID)
		}
		usedIDs[target.ID] = true

		if upd.Delete {
			var impact float64
			if target.Type == models.TypeIncome {
				impact = -target.Amount
			} else {
				impact = target.Amount
			}
			diff := models.BatchUpdateDiffItem{
				TransactionID: target.ID,
				Description:   target.Description,
				Type:          target.Type,
				Action:        "DELETE",
				OldAmount:     target.Amount,
				NewAmount:     0,
				Delta:         -target.Amount,
			}
			result.NetBalanceImpact = math.Round((result.NetBalanceImpact+impact)*100) / 100
			result.DeletedCount++
			result.Changes = append(result.Changes, diff)
			plan = append(plan, resolvedAction{existing: *target, item: upd, diff: diff})
			continue
		}

		// Normalize status if provided before validating
		if upd.Status != nil {
			st := models.ExpenseStatus(strings.ToUpper(string(*upd.Status)))
			upd.Status = &st
		}

		// Validate the update payload against the existing transaction
		updateReq := models.UpdateTransactionRequest{
			Amount:      upd.Amount,
			Description: upd.Description,
			Category:    upd.Category,
			Date:        upd.Date,
			Status:      upd.Status,
			PaidAmount:  upd.PaidAmount,
		}
		if err := middleware.ValidateUpdateRequest(&updateReq, target); err != nil {
			return nil, fmt.Errorf("validation failed for %q: %w", target.Description, err)
		}

		needsReceipt := upd.Status != nil && *upd.Status == models.StatusPaid &&
			target.Type == models.TypeExpense &&
			(target.ReceiptImage == nil || *target.ReceiptImage == "")
		if needsReceipt {
			result.MissingReceiptCount++
			result.MissingReceiptItems = append(result.MissingReceiptItems, target.Description)
			if req.DryRun {
				result.Warnings = append(result.Warnings, fmt.Sprintf("⚠️ %q ยังไม่มีรูปสลิปแนบ (ส่งรูปสลิปเพื่อตัดบิล หรือยืนยันบันทึกแบบไม่แนบสลิปได้)", target.Description))
			} else if !req.AllowWithoutReceipt {
				return nil, fmt.Errorf("failed to update %q: receipt image is required to set expense status to PAID", target.Description)
			}
		}

		newAmount := target.Amount
		if upd.Amount != nil {
			newAmount = *upd.Amount
		}
		delta := math.Round((newAmount-target.Amount)*100) / 100
		var impact float64
		if target.Type == models.TypeIncome {
			impact = delta
		} else {
			impact = -delta
		}

		var anomaly string
		if upd.Amount != nil && target.Amount > 0 {
			ratio := newAmount / target.Amount
			if ratio >= 3.0 || ratio <= 0.2 {
				anomaly = fmt.Sprintf("⚠️ ยอดใหม่ของ %q ต่างจากเดิมมาก (฿%.2f → ฿%.2f) กรุณาตรวจสอบ", target.Description, target.Amount, newAmount)
				result.Warnings = append(result.Warnings, anomaly)
			}
		}

		diff := models.BatchUpdateDiffItem{
			TransactionID:  target.ID,
			Description:    target.Description,
			Type:           target.Type,
			Action:         "UPDATE",
			OldAmount:      target.Amount,
			NewAmount:      newAmount,
			Delta:          delta,
			OldStatus:      target.Status,
			NewStatus:      upd.Status,
			MissingReceipt: needsReceipt,
			AnomalyWarning: anomaly,
		}
		if upd.Description != nil && *upd.Description != target.Description {
			diff.OldDescription = target.Description
			diff.NewDescription = *upd.Description
		}
		if upd.Category != nil && *upd.Category != target.Category {
			diff.OldCategory = target.Category
			diff.NewCategory = *upd.Category
		}

		result.NetBalanceImpact = math.Round((result.NetBalanceImpact+impact)*100) / 100
		result.UpdatedCount++
		result.Changes = append(result.Changes, diff)
		plan = append(plan, resolvedAction{existing: *target, item: upd, diff: diff})
	}

	if req.DryRun {
		return result, nil
	}

	// Execute all updates & deletions
	for _, step := range plan {
		if step.item.Delete {
			if err := s.txRepo.Delete(ctx, step.existing.ID, actor.GroupID); err != nil {
				return nil, fmt.Errorf("failed to delete %q: %w", step.existing.Description, err)
			}
			s.logActivity(ctx, actor.GroupID, actor.UserID, "DELETE_TRANSACTION", "transaction", step.existing.ID, "")
			continue
		}

		updateReq := models.UpdateTransactionRequest{
			Amount:              step.item.Amount,
			Description:         step.item.Description,
			Category:            step.item.Category,
			Date:                step.item.Date,
			Status:              step.item.Status,
			PaidAmount:          step.item.PaidAmount,
			AllowWithoutReceipt: req.AllowWithoutReceipt,
		}
		updated, err := s.txRepo.Update(ctx, step.existing.ID, actor.GroupID, updateReq)
		if err != nil {
			return nil, fmt.Errorf("failed to update %q: %w", step.existing.Description, err)
		}
		if updated != nil {
			s.syncPaidTransition(ctx, &step.existing, updated, actor)
			meta := fmt.Sprintf(`{"amount":%.2f,"type":"%s","category":"%s"}`, updated.Amount, updated.Type, updated.Category)
			if step.diff.MissingReceipt && req.AllowWithoutReceipt {
				meta = fmt.Sprintf(`{"amount":%.2f,"type":"%s","category":"%s","withoutReceipt":true}`, updated.Amount, updated.Type, updated.Category)
			}
			s.logActivity(ctx, actor.GroupID, actor.UserID, "UPDATE_TRANSACTION", "transaction", updated.ID, meta)
		}
	}

	return result, nil
}

func findSingleTransactionMatch(query string, txs []models.Transaction) (*models.Transaction, error) {
	qTrim := strings.ToLower(strings.TrimSpace(query))
	qNorm := normalizeTextToken(query)
	if qNorm == "" {
		return nil, errors.New("matchDescription cannot be empty")
	}

	// 1. Exact description match
	var exact []models.Transaction
	for _, tx := range txs {
		if strings.ToLower(strings.TrimSpace(tx.Description)) == qTrim || normalizeTextToken(tx.Description) == qNorm {
			exact = append(exact, tx)
		}
	}
	if len(exact) == 1 {
		cp := exact[0]
		return &cp, nil
	}
	if len(exact) > 1 {
		return nil, fmt.Errorf("พบรายการชื่อ %q หลายรายการในเดือนนี้ (%d รายการ) กรุณาระบุ transactionId หรือชื่อที่เฉพาะเจาะจงขึ้น", query, len(exact))
	}

	// 2. Substring match on description or category
	var partial []models.Transaction
	for _, tx := range txs {
		dNorm := normalizeTextToken(tx.Description)
		cNorm := normalizeTextToken(tx.Category)
		if strings.Contains(dNorm, qNorm) || strings.Contains(qNorm, dNorm) || strings.Contains(cNorm, qNorm) {
			partial = append(partial, tx)
		}
	}
	if len(partial) == 1 {
		cp := partial[0]
		return &cp, nil
	}
	if len(partial) == 0 {
		return nil, fmt.Errorf("ไม่พบรายการ %q ในเดือนที่ระบุ", query)
	}

	names := make([]string, 0, len(partial))
	for _, p := range partial {
		names = append(names, fmt.Sprintf("%s (฿%.2f)", p.Description, p.Amount))
	}
	return nil, fmt.Errorf("พบหลายรายการที่ตรงกับ %q: %s กรุณาระบุให้ชัดเจนขึ้น", query, strings.Join(names, ", "))
}

// PayPendingBillWithSync marks a pending bill PAID, enforces group scoping, optionally adjusts the
// billed amount to match the actual slip amount, performs two-way credit/loan sync, and learns payee aliases.
func (s *OpsService) PayPendingBillWithSync(ctx context.Context, actor *models.ActorContext, req models.TelegramPayBillRequest) (*models.Transaction, error) {
	if req.TransactionID == "" {
		return nil, errors.New("transactionId is required")
	}

	existing, err := s.txRepo.GetByID(ctx, req.TransactionID, actor.GroupID)
	if err != nil {
		return nil, fmt.Errorf("failed to load transaction: %w", err)
	}
	if existing == nil {
		return nil, errors.New("transaction not found in this group")
	}
	if existing.Type != models.TypeExpense {
		return nil, errors.New("only expense bills can be paid")
	}

	paidAmount := req.PaidAmount
	if paidAmount <= 0 {
		paidAmount = existing.Amount
	}

	st := models.StatusPaid
	updReq := models.UpdateTransactionRequest{
		Status:              &st,
		PaidAmount:          &paidAmount,
		AllowWithoutReceipt: req.AllowWithoutReceipt,
	}
	if req.ReceiptImage != "" {
		rcpt := req.ReceiptImage
		updReq.ReceiptImage = &rcpt
	}
	if req.AdjustAmountToPaid && paidAmount > 0 {
		amt := paidAmount
		updReq.Amount = &amt
	}

	if err := middleware.ValidateUpdateRequest(&updReq, existing); err != nil {
		return nil, err
	}

	updated, err := s.txRepo.Update(ctx, existing.ID, actor.GroupID, updReq)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, errors.New("transaction not found")
	}

	s.syncPaidTransition(ctx, existing, updated, actor)

	// Learn payee alias for future slip matching
	if s.mcpRepo != nil && strings.TrimSpace(req.PayeeName) != "" {
		if norm := NormalizePayeeName(req.PayeeName); norm != "" {
			_, _ = s.mcpRepo.UpsertPayeeAlias(ctx, &models.PayeeAlias{
				GroupID:           actor.GroupID,
				NormalizedPayee:   norm,
				RawPayee:          strings.TrimSpace(req.PayeeName),
				BankName:          strings.TrimSpace(req.BankName),
				TargetDescription: updated.Description,
				TargetCategory:    updated.Category,
				CreditAccountID:   updated.CreditAccountID,
				LoanID:            updated.LoanID,
			})
		}
	}

	// Track slip reference to prevent accidental duplicate submissions
	if s.mcpRepo != nil && strings.TrimSpace(req.SlipRefNo) != "" {
		_ = s.mcpRepo.RecordSlipReference(ctx, actor.GroupID, req.SlipRefNo, updated.ID, paidAmount)
	}

	withoutRcpt := req.ReceiptImage == "" && (existing.ReceiptImage == nil || *existing.ReceiptImage == "") && req.AllowWithoutReceipt
	s.logActivity(ctx, actor.GroupID, actor.UserID, "UPDATE_TRANSACTION", "transaction", updated.ID,
		fmt.Sprintf(`{"amount":%.2f,"paidAmount":%.2f,"status":"PAID","source":"%s","withoutReceipt":%t}`, updated.Amount, paidAmount, actor.Source, withoutRcpt))

	return updated, nil
}

func (s *OpsService) syncPaidTransition(ctx context.Context, existing, updated *models.Transaction, actor *models.ActorContext) {
	if existing == nil || updated == nil {
		return
	}
	wasPaid := existing.Status != nil && *existing.Status == models.StatusPaid
	isPaid := updated.Status != nil && *updated.Status == models.StatusPaid
	if wasPaid || !isPaid {
		return
	}

	paidAmount := updated.Amount
	if updated.PaidAmount != nil && *updated.PaidAmount > 0 {
		paidAmount = *updated.PaidAmount
	}

	if s.creditRepo != nil && updated.CreditAccountID != nil && *updated.CreditAccountID != "" {
		acc, err := s.creditRepo.GetAccountByID(ctx, *updated.CreditAccountID, actor.GroupID)
		if err == nil && acc != nil {
			if acc.BalanceMode == models.CreditBalanceMode("PRINCIPAL_SPLIT") {
				updated.CreditPostingStatus = "MANUAL_REQUIRED"
			} else {
				payType := models.CreditPayCustom
				creditTx := models.CreditTransaction{
					ID:           uuid.New().String(),
					AccountID:    acc.ID,
					Type:         models.CreditTxPayment,
					Amount:       paidAmount,
					Date:         time.Now().In(bangkokLoc).Format("2006-01-02"),
					Description:  fmt.Sprintf("ชำระผ่าน Dashboard: %s", updated.Description),
					PaymentType:  &payType,
					ReceiptImage: updated.ReceiptImage,
				}
				if insts, iErr := s.creditRepo.ListInstallments(ctx, acc.ID); iErr == nil {
					for _, inst := range insts {
						if inst.Status == models.InstallmentStatusActive && inst.PaidTerms < inst.TotalTerms {
							idCopy := inst.ID
							creditTx.InstallmentID = &idCopy
							break
						}
					}
				}
				if err := s.creditRepo.AddLegacyTransaction(ctx, &creditTx, acc.ID); err != nil {
					log.Printf("WARN: mcp sync credit payment failed: %v", err)
				}
			}
		}
	}

	if s.loanRepo != nil && updated.LoanID != nil && *updated.LoanID != "" {
		entry := models.LoanEntry{
			ID:           uuid.New().String(),
			LoanID:       *updated.LoanID,
			EntryType:    models.EntryInstallment,
			Amount:       paidAmount,
			Date:         updated.Date,
			Description:  fmt.Sprintf("ชำระผ่าน Dashboard: %s", updated.Description),
			ReceiptImage: updated.ReceiptImage,
		}
		if err := s.loanRepo.AddEntry(ctx, &entry); err != nil {
			log.Printf("WARN: mcp sync loan payment failed: %v", err)
		}
	}
}

// MatchSlipCandidates scores pending bills against extracted slip metadata using learned payee aliases,
// amount proximity, bank/account hints, date proximity, and multi-bill subset-sum combinations.
func (s *OpsService) MatchSlipCandidates(ctx context.Context, actor *models.ActorContext, req models.MatchSlipRequest) (*models.MatchSlipResponse, error) {
	if req.Amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	resp := &models.MatchSlipResponse{
		Candidates:          make([]models.SlipMatchCandidate, 0),
		MultiBillCandidates: make([]models.SlipMatchComboCandidate, 0),
	}

	if s.mcpRepo != nil && strings.TrimSpace(req.RefNo) != "" {
		if dupTxID, found, err := s.mcpRepo.HasSlipReference(ctx, actor.GroupID, req.RefNo); err == nil && found {
			resp.IsDuplicateSlip = true
			resp.DuplicateTransactionID = dupTxID
		}
	}

	bills, err := s.mcpRepo.ListPendingBillsDetailed(ctx, actor.GroupID, req.Month, req.Year, 60)
	if err != nil {
		return nil, err
	}

	var learnedAlias *models.PayeeAlias
	normPayee := NormalizePayeeName(req.RecipientName)
	if normPayee != "" {
		if alias, aErr := s.mcpRepo.FindPayeeAlias(ctx, actor.GroupID, normPayee); aErr == nil && alias != nil {
			learnedAlias = alias
			resp.LearnedAlias = alias
		}
	}

	creditMap := make(map[string]models.CreditAccount)
	if s.creditRepo != nil {
		if accs, cErr := s.creditRepo.ListAccountsByGroup(ctx, actor.GroupID); cErr == nil {
			for _, acc := range accs {
				creditMap[acc.ID] = acc
			}
		}
	}
	loanMap := make(map[string]models.Loan)
	if s.loanRepo != nil {
		if loans, lErr := s.loanRepo.ListByGroup(ctx, actor.GroupID); lErr == nil {
			for _, l := range loans {
				loanMap[l.ID] = l
			}
		}
	}

	slipDate, hasSlipDate := parseFlexibleDate(req.Date)
	slipHints := strings.ToLower(strings.Join([]string{req.RecipientName, req.RecipientBank, req.Memo, req.Caption}, " "))
	slipHintNorm := normalizeTextToken(slipHints)

	scored := make([]models.SlipMatchCandidate, 0, len(bills))
	hasExactSingle := false

	for _, b := range bills {
		paid := 0.0
		if b.PaidAmount != nil {
			paid = *b.PaidAmount
		}
		remaining := b.Amount - paid
		if remaining <= 0 {
			remaining = b.Amount
		}

		score := 0
		reasons := make([]string, 0, 4)

		// Signal 1: Learned Payee Alias (+45)
		if learnedAlias != nil {
			aliasMatched := false
			if learnedAlias.CreditAccountID != nil && b.CreditAccountID != nil && *learnedAlias.CreditAccountID == *b.CreditAccountID {
				aliasMatched = true
			} else if learnedAlias.LoanID != nil && b.LoanID != nil && *learnedAlias.LoanID == *b.LoanID {
				aliasMatched = true
			} else if normalizeTextToken(learnedAlias.TargetDescription) != "" &&
				(normalizeTextToken(learnedAlias.TargetDescription) == normalizeTextToken(b.Description) ||
					strings.Contains(normalizeTextToken(b.Description), normalizeTextToken(learnedAlias.TargetDescription))) {
				aliasMatched = true
			}
			if aliasMatched {
				score += 45
				reasons = append(reasons, fmt.Sprintf("จำชื่อผู้รับเดิม (%s → %s)", learnedAlias.RawPayee, b.Description))
			}
		}

		// Signal 2: Amount Proximity (+10..45)
		absDiff := math.Abs(req.Amount - remaining)
		switch {
		case absDiff < 0.01:
			score += 45
			hasExactSingle = true
			reasons = append(reasons, "ยอดตรงเป๊ะ")
		case absDiff <= math.Max(50, remaining*0.03):
			score += 35
			reasons = append(reasons, fmt.Sprintf("ยอดใกล้เคียงมาก (ต่าง ฿%.2f)", absDiff))
		case absDiff <= math.Max(300, remaining*0.12):
			score += 22
			reasons = append(reasons, fmt.Sprintf("ยอดใกล้เคียง (ต่าง ฿%.2f)", absDiff))
		case req.Amount < remaining && req.Amount >= remaining*0.2:
			score += 10
			reasons = append(reasons, "อาจเป็นการจ่ายบางส่วน")
		}

		// Signal 3: Name / Bank / Memo / Caption / Linked Account (up to +30)
		nameScore := 0
		descNorm := normalizeTextToken(b.Description)
		catNorm := normalizeTextToken(b.Category)
		if slipHintNorm != "" && descNorm != "" && (strings.Contains(slipHintNorm, descNorm) || strings.Contains(descNorm, slipHintNorm)) {
			nameScore += 22
			reasons = append(reasons, "ชื่อในสลิป/ข้อความตรงกับรายการ")
		}
		if b.CreditAccountID != nil {
			if acc, ok := creditMap[*b.CreditAccountID]; ok {
				accNorm := normalizeTextToken(acc.Name)
				bankNorm := normalizeTextToken(acc.Bank)
				if accNorm != "" && strings.Contains(slipHintNorm, accNorm) {
					nameScore += 20
					reasons = append(reasons, fmt.Sprintf("ตรงกับบัญชีบัตร %s", acc.Name))
				} else if bankNorm != "" && strings.Contains(slipHintNorm, bankNorm) {
					nameScore += 15
					reasons = append(reasons, fmt.Sprintf("ตรงกับธนาคาร %s", acc.Bank))
				}
			}
		}
		if b.LoanID != nil {
			if loan, ok := loanMap[*b.LoanID]; ok {
				cpNorm := normalizeTextToken(loan.Counterparty)
				lNorm := normalizeTextToken(loan.Name)
				if (cpNorm != "" && strings.Contains(slipHintNorm, cpNorm)) || (lNorm != "" && strings.Contains(slipHintNorm, lNorm)) {
					nameScore += 20
					reasons = append(reasons, fmt.Sprintf("ตรงกับสินเชื่อ %s", loan.Name))
				}
			}
		}
		if domainKeywordMatch(slipHints, strings.ToLower(b.Description+" "+b.Category)) {
			nameScore += 16
			reasons = append(reasons, "คีย์เวิร์ดผู้รับ/หมวดหมู่สอดคล้องกัน")
		}
		if catNorm != "" && strings.Contains(slipHintNorm, catNorm) {
			nameScore += 8
		}
		if nameScore > 30 {
			nameScore = 30
		}
		score += nameScore

		// Signal 4: Date Proximity (+5..10)
		if hasSlipDate {
			if billDate, ok := parseFlexibleDate(b.Date); ok {
				days := math.Abs(slipDate.Sub(billDate).Hours() / 24)
				if days <= 5 {
					score += 10
					reasons = append(reasons, "วันที่ใกล้กำหนดชำระ")
				} else if days <= 10 {
					score += 5
				}
			}
		}

		if score > 100 {
			score = 100
		}
		if score < 25 {
			continue
		}

		conf := "LOW"
		if score >= 75 {
			conf = "HIGH"
		} else if score >= 45 {
			conf = "MEDIUM"
		}

		bc := ""
		if b.BillingCycle != nil {
			bc = *b.BillingCycle
		}
		scored = append(scored, models.SlipMatchCandidate{
			TransactionID:   b.ID,
			Description:     b.Description,
			Category:        b.Category,
			Amount:          b.Amount,
			PaidAmount:      paid,
			RemainingAmount: math.Round(remaining*100) / 100,
			Date:            b.Date,
			BillingCycle:    bc,
			CreditAccountID: b.CreditAccountID,
			LoanID:          b.LoanID,
			Score:           score,
			Confidence:      conf,
			AmountDiff:      math.Round((req.Amount-remaining)*100) / 100,
			Reasons:         reasons,
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return math.Abs(scored[i].AmountDiff) < math.Abs(scored[j].AmountDiff)
	})
	if len(scored) > 5 {
		scored = scored[:5]
	}
	resp.Candidates = scored

	// Multi-bill subset-sum detection when no exact single-bill match was found
	if !hasExactSingle && len(bills) >= 2 {
		limit := len(bills)
		if limit > 15 {
			limit = 15
		}
		subset := bills[:limit]
		for i := 0; i < len(subset); i++ {
			remI := effectiveRemaining(subset[i])
			for j := i + 1; j < len(subset); j++ {
				sum2 := remI + effectiveRemaining(subset[j])
				if math.Abs(sum2-req.Amount) <= 1.0 {
					resp.MultiBillCandidates = append(resp.MultiBillCandidates, models.SlipMatchComboCandidate{
						TransactionIDs: []string{subset[i].ID, subset[j].ID},
						Descriptions:   []string{subset[i].Description, subset[j].Description},
						CombinedAmount: math.Round(sum2*100) / 100,
						AmountDiff:     math.Round((req.Amount-sum2)*100) / 100,
						Score:          85,
						Reason:         fmt.Sprintf("ยอดรวม 2 บิล (%s + %s = ฿%.2f) ตรงกับสลิป", subset[i].Description, subset[j].Description, sum2),
					})
				}
				if len(resp.MultiBillCandidates) >= 2 {
					break
				}
				for k := j + 1; k < len(subset); k++ {
					sum3 := sum2 + effectiveRemaining(subset[k])
					if math.Abs(sum3-req.Amount) <= 1.0 {
						resp.MultiBillCandidates = append(resp.MultiBillCandidates, models.SlipMatchComboCandidate{
							TransactionIDs: []string{subset[i].ID, subset[j].ID, subset[k].ID},
							Descriptions:   []string{subset[i].Description, subset[j].Description, subset[k].Description},
							CombinedAmount: math.Round(sum3*100) / 100,
							AmountDiff:     math.Round((req.Amount-sum3)*100) / 100,
							Score:          80,
							Reason:         fmt.Sprintf("ยอดรวม 3 บิล (%s + %s + %s = ฿%.2f) ตรงกับสลิป", subset[i].Description, subset[j].Description, subset[k].Description, sum3),
						})
					}
					if len(resp.MultiBillCandidates) >= 2 {
						break
					}
				}
			}
			if len(resp.MultiBillCandidates) >= 2 {
				break
			}
		}
	}

	return resp, nil
}

func effectiveRemaining(tx models.Transaction) float64 {
	paid := 0.0
	if tx.PaidAmount != nil {
		paid = *tx.PaidAmount
	}
	rem := tx.Amount - paid
	if rem <= 0 {
		return tx.Amount
	}
	return rem
}

func parseFlexibleDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s[:10])
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func domainKeywordMatch(slipText, billText string) bool {
	groups := [][]string{
		{"ค่าไฟ", "ไฟฟ้า", "mea", "pea", "electric", "การไฟฟ้า"},
		{"ค่าน้ำ", "ประปา", "mwa", "pwa", "water", "การประปา"},
		{"ค่าเน็ต", "อินเทอร์เน็ต", "เน็ต", "ais", "true", "dtac", "3bb", "nt", "tot", "internet", "มือถือ"},
		{"ค่าห้อง", "ค่าเช่า", "หอพัก", "คอนโด", "rent"},
		{"uob", "tmrw", "ยูโอบี"},
		{"scb", "ไทยพาณิชย์", "upcash", "cardx"},
		{"kbank", "กสิกร"},
		{"ktb", "กรุงไทย"},
		{"ktc", "เคทีซี"},
		{"firstchoice", "กรุงศรีเฟิร์สช้อยส์", "krungsri", "กรุงศรี"},
		{"finnix", "ฟินนิกซ์"},
		{"moneythunder", "มันนี่ทันเดอร์", "thunder"},
		{"cimb", "ผ่อนรถ", "ซีไอเอ็มบี"},
	}
	for _, kwGroup := range groups {
		inSlip, inBill := false, false
		for _, kw := range kwGroup {
			if strings.Contains(slipText, kw) {
				inSlip = true
			}
			if strings.Contains(billText, kw) {
				inBill = true
			}
		}
		if inSlip && inBill {
			return true
		}
	}
	return false
}

// ComputeSyncDuesPreview computes credit card and loan due matches for a billing month.
func (s *OpsService) ComputeSyncDuesPreview(ctx context.Context, actor *models.ActorContext, month, year int) (*models.SyncDuesPreviewResponse, error) {
	if month < 1 || month > 12 {
		return nil, errors.New("month must be between 1 and 12")
	}
	if year < 2000 || year > 2100 {
		return nil, errors.New("year must be between 2000 and 2100")
	}

	txRes, err := s.txRepo.GetByMonthYear(ctx, month, year, actor.GroupID)
	if err != nil {
		return nil, err
	}

	availAccounts, splitAccountIDs := s.loadSyncDueAccountsWithSplit(ctx, actor.GroupID)
	matches := make([]models.SyncDueMatchItem, 0)

	for _, tx := range txRes.Transactions {
		if tx.Type != models.TypeExpense {
			continue
		}

		var matchedAcc *models.SyncDueAvailableAccount
		if tx.CreditAccountID != nil && *tx.CreditAccountID != "" {
			for i := range availAccounts {
				if availAccounts[i].Type == "CREDIT_ACCOUNT" && availAccounts[i].ID == *tx.CreditAccountID {
					matchedAcc = &availAccounts[i]
					break
				}
			}
		} else if tx.LoanID != nil && *tx.LoanID != "" {
			for i := range availAccounts {
				if availAccounts[i].Type == "LOAN" && availAccounts[i].ID == *tx.LoanID {
					matchedAcc = &availAccounts[i]
					break
				}
			}
		}
		if matchedAcc == nil {
			matchedAcc = matchAccountByDescription(tx.Description, availAccounts)
		}

		hasActualPayment := (tx.Status != nil && *tx.Status == models.StatusPaid) ||
			(tx.PaidAmount != nil && *tx.PaidAmount > 0) || (tx.ReceiptImage != nil && *tx.ReceiptImage != "")
		if hasActualPayment && ((tx.CreditAccountID != nil && splitAccountIDs[*tx.CreditAccountID]) ||
			(matchedAcc != nil && matchedAcc.Type == "CREDIT_ACCOUNT" && splitAccountIDs[matchedAcc.ID])) {
			continue
		}

		isCreditCategory := strings.Contains(strings.ToLower(tx.Category), "บัตร") ||
			strings.Contains(strings.ToLower(tx.Category), "credit") ||
			strings.Contains(strings.ToLower(tx.Category), "หนี้") ||
			strings.Contains(strings.ToLower(tx.Category), "เงินกู้") ||
			strings.Contains(strings.ToLower(tx.Category), "loan")

		if matchedAcc != nil || isCreditCategory {
			statusStr := "PENDING"
			if tx.Status != nil {
				statusStr = string(*tx.Status)
			}
			item := models.SyncDueMatchItem{
				TransactionID:          tx.ID,
				TransactionDescription: tx.Description,
				Category:               tx.Category,
				CurrentAmount:          tx.Amount,
				Date:                   tx.Date,
				Status:                 statusStr,
			}
			if matchedAcc != nil {
				item.MatchedType = matchedAcc.Type
				item.MatchedID = matchedAcc.ID
				item.MatchedName = matchedAcc.Name
				item.DueAmount = matchedAcc.DueAmount
				item.FullAmount = matchedAcc.FullAmount
				item.SuggestedAmount = matchedAcc.DueAmount
				item.SelectedAmountType = "DUE"
				item.Diff = math.Round((item.SuggestedAmount-item.CurrentAmount)*100) / 100
			}
			matches = append(matches, item)
		}
	}

	return &models.SyncDuesPreviewResponse{
		Month:             month,
		Year:              year,
		Matches:           matches,
		AvailableAccounts: availAccounts,
	}, nil
}

func (s *OpsService) loadSyncDueAccounts(ctx context.Context, groupID string) ([]models.SyncDueAvailableAccount, error) {
	accs, _ := s.loadSyncDueAccountsWithSplit(ctx, groupID)
	return accs, nil
}

func (s *OpsService) loadSyncDueAccountsWithSplit(ctx context.Context, groupID string) ([]models.SyncDueAvailableAccount, map[string]bool) {
	availAccounts := make([]models.SyncDueAvailableAccount, 0)
	splitAccountIDs := make(map[string]bool)

	if s.creditRepo != nil {
		if accs, err := s.creditRepo.ListAccountsByGroup(ctx, groupID); err == nil {
			for _, acc := range accs {
				splitAccountIDs[acc.ID] = acc.BalanceMode == models.CreditBalanceMode("PRINCIPAL_SPLIT")
				insts, _ := s.creditRepo.ListInstallments(ctx, acc.ID)
				txs, _ := s.creditRepo.ListTransactions(ctx, acc.ID)
				detail := handlers.ComputeAccountDetailPublic(acc, insts, txs)

				due := detail.TotalDueThisMonth
				if !detail.UsesStatementMinimum && due <= 0 {
					due = detail.EstimatedMinPayment
				}
				if !detail.UsesStatementMinimum && due <= 0 && detail.CurrentBalance > 0 {
					due = detail.CurrentBalance
				}
				availAccounts = append(availAccounts, models.SyncDueAvailableAccount{
					Type:       "CREDIT_ACCOUNT",
					ID:         acc.ID,
					Name:       acc.Name,
					DueAmount:  due,
					FullAmount: detail.CurrentBalance,
				})
			}
		}
	}

	if s.loanRepo != nil {
		if loans, err := s.loanRepo.ListByGroup(ctx, groupID); err == nil {
			for _, l := range loans {
				if l.Type == models.LoanBorrow && l.Status == models.LoanActive {
					instAmt := 0.0
					if l.InstallmentAmount != nil {
						instAmt = *l.InstallmentAmount
					}
					availAccounts = append(availAccounts, models.SyncDueAvailableAccount{
						Type:       "LOAN",
						ID:         l.ID,
						Name:       l.Name,
						DueAmount:  instAmt,
						FullAmount: l.Principal,
					})
				}
			}
		}
	}

	return availAccounts, splitAccountIDs
}

func matchAccountByDescription(desc string, accounts []models.SyncDueAvailableAccount) *models.SyncDueAvailableAccount {
	normDesc := normalizeTextToken(desc)
	if normDesc == "" {
		return nil
	}
	for i := range accounts {
		normName := normalizeTextToken(accounts[i].Name)
		if normName != "" && (normDesc == normName || strings.Contains(normDesc, normName) || strings.Contains(normName, normDesc)) {
			return &accounts[i]
		}
	}
	for i := range accounts {
		normName := normalizeTextToken(accounts[i].Name)
		if (strings.Contains(normDesc, "cashplus") || strings.Contains(normDesc, "cashplusuob")) && strings.Contains(normName, "cashplus") {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "uob") || strings.Contains(normDesc, "tmrw")) && (strings.Contains(normName, "tmrw") || strings.Contains(normName, "uob")) && !strings.Contains(normDesc, "cashplus") && !strings.Contains(normName, "cashplus") {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "upcash") || strings.Contains(normDesc, "scbupcash")) && strings.Contains(normName, "upcash") {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "firstchoice") || strings.Contains(normDesc, "first")) && strings.Contains(normName, "firstchoice") {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "moneythunder") || strings.Contains(normDesc, "thunder")) && strings.Contains(normName, "moneythunder") {
			return &accounts[i]
		}
		if strings.Contains(normDesc, "finnix") && strings.Contains(normName, "finnix") {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "ผ่อนรถ") || strings.Contains(normDesc, "cimb")) && (strings.Contains(normName, "ผ่อนรถ") || strings.Contains(normName, "cimb")) {
			return &accounts[i]
		}
		if (strings.Contains(normDesc, "krungthai") || strings.Contains(normDesc, "ktb")) && (strings.Contains(normName, "krungthai") || strings.Contains(normName, "ktb")) {
			return &accounts[i]
		}
	}
	return nil
}

func (s *OpsService) logActivity(ctx context.Context, groupID, userID, action, entityType, entityID, details string) {
	if s.activityRepo == nil || s.groupRepo == nil {
		return
	}
	isMulti, err := s.groupRepo.GroupHasMultipleMembers(ctx, groupID)
	if err != nil || !isMulti {
		return
	}
	entry := &models.ActivityLogEntry{
		ID:         uuid.New().String(),
		GroupID:    groupID,
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.activityRepo.CreateEntry(ctx, entry); err != nil {
		log.Printf("WARN: mcp logActivity failed: %v", err)
	}
}
