package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/models"
)

// DigestDueItem describes an upcoming credit card or loan payment due within the alert window.
type DigestDueItem struct {
	Kind      string  `json:"kind"` // "CREDIT_ACCOUNT" or "LOAN"
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	DueDate   string  `json:"dueDate"`
	DaysUntil int     `json:"daysUntil"`
	Amount    float64 `json:"amount"`
}

// DigestUtilizationAlert flags an active credit card whose utilization exceeds the threshold.
type DigestUtilizationAlert struct {
	AccountID   string  `json:"accountId"`
	Name        string  `json:"name"`
	Balance     float64 `json:"balance"`
	CreditLimit float64 `json:"creditLimit"`
	Utilization float64 `json:"utilization"`
}

// GroupDigest summarizes upcoming dues, utilization warnings, and monthly spending pace for a group.
type GroupDigest struct {
	GroupID              string                   `json:"groupId"`
	GroupName            string                   `json:"groupName"`
	Date                 string                   `json:"date"`
	IsSunday             bool                     `json:"isSunday"`
	UpcomingCreditDues   []DigestDueItem          `json:"upcomingCreditDues"`
	UpcomingLoanDues     []DigestDueItem          `json:"upcomingLoanDues"`
	HighUtilizationCards []DigestUtilizationAlert `json:"highUtilizationCards"`
	PendingBillsCount    int                      `json:"pendingBillsCount"`
	PendingBillsTotal    float64                  `json:"pendingBillsTotal"`
	MonthlyIncome        float64                  `json:"monthlyIncome"`
	MonthlyExpense       float64                  `json:"monthlyExpense"`
	SpendingPacePct      float64                  `json:"spendingPacePct"`
	DaysLeftInMonth      int                      `json:"daysLeftInMonth"`
	HasActionableItems   bool                     `json:"hasActionableItems"`
	TelegramSent         bool                     `json:"telegramSent,omitempty"`
}

// DailyDigestCronResponse summarizes the result of a daily digest cron run across linked Telegram groups.
type DailyDigestCronResponse struct {
	ProcessedAt   string        `json:"processedAt"`
	Date          string        `json:"date"`
	IsSunday      bool          `json:"isSunday"`
	DryRun        bool          `json:"dryRun"`
	GroupsChecked int           `json:"groupsChecked"`
	AlertsSent    int           `json:"alertsSent"`
	Results       []GroupDigest `json:"results"`
}

// BuildGroupDigest inspects upcoming credit/loan dues, high credit utilization, and monthly spending pace.
func (s *OpsService) BuildGroupDigest(ctx context.Context, groupID, groupName, scopedUserID string, daysAhead int, refTime time.Time) (*GroupDigest, error) {
	if daysAhead < 0 {
		daysAhead = 3
	}
	ref := refTime.In(bangkokLoc)
	today := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, bangkokLoc)
	lastDay := daysInMonth(today.Year(), int(today.Month()))

	digest := &GroupDigest{
		GroupID:              groupID,
		GroupName:            groupName,
		Date:                 today.Format("2006-01-02"),
		IsSunday:             today.Weekday() == time.Sunday,
		UpcomingCreditDues:   make([]DigestDueItem, 0),
		UpcomingLoanDues:     make([]DigestDueItem, 0),
		HighUtilizationCards: make([]DigestUtilizationAlert, 0),
		DaysLeftInMonth:      lastDay - today.Day(),
	}

	// 1. Monthly dashboard summary + pending bills
	if s.txRepo != nil {
		if txRes, err := s.txRepo.GetByMonthYear(ctx, int(today.Month()), today.Year(), groupID); err == nil {
			digest.MonthlyIncome = txRes.Summary.TotalIncome
			digest.MonthlyExpense = txRes.Summary.TotalPaid + txRes.Summary.TotalPending
			if digest.MonthlyIncome > 0 {
				digest.SpendingPacePct = (digest.MonthlyExpense / digest.MonthlyIncome) * 100
			}
			for _, tx := range txRes.Transactions {
				if tx.Type == models.TypeExpense && tx.Status != nil && *tx.Status == models.StatusPending {
					rem := effectiveRemaining(tx)
					digest.PendingBillsCount++
					digest.PendingBillsTotal += rem
				}
			}
		}
	}

	// 2. Credit cards & cash cards due within daysAhead or utilization >= 75%
	if s.creditRepo != nil {
		if accounts, err := s.creditRepo.ListAccountsByGroup(ctx, groupID, scopedUserID); err == nil {
			ids := make([]string, len(accounts))
			for i, acc := range accounts {
				ids[i] = acc.ID
			}
			instsMap, _ := s.creditRepo.ListInstallmentsByAccountIDs(ctx, ids)
			txsMap, _ := s.creditRepo.ListTransactionsByAccountIDs(ctx, ids)

			for _, acc := range accounts {
				if acc.Status != models.CreditStatusActive {
					continue
				}
				detail := handlers.ComputeAccountDetailPublic(acc, instsMap[acc.ID], txsMap[acc.ID], today)
				if acc.CreditLimit > 0 && detail.CreditUtilization >= 75 {
					digest.HighUtilizationCards = append(digest.HighUtilizationCards, DigestUtilizationAlert{
						AccountID:   acc.ID,
						Name:        acc.Name,
						Balance:     detail.CurrentBalance,
						CreditLimit: acc.CreditLimit,
						Utilization: detail.CreditUtilization,
					})
				}

				if detail.TotalDueThisMonth > 0 && !detail.IsPaidThisMonth {
					dueDate, ok := resolveNextDueDate(acc.StatementDueDate, acc.PaymentDueDay, today)
					if ok {
						daysUntil := int(dueDate.Sub(today).Hours() / 24)
						if daysUntil >= 0 && daysUntil <= daysAhead {
							digest.UpcomingCreditDues = append(digest.UpcomingCreditDues, DigestDueItem{
								Kind:      "CREDIT_ACCOUNT",
								ID:        acc.ID,
								Name:      acc.Name,
								DueDate:   dueDate.Format("2006-01-02"),
								DaysUntil: daysUntil,
								Amount:    detail.TotalDueThisMonth,
							})
						}
					}
				}
			}
		}
	}

	// 3. Active borrow loans due within daysAhead
	if s.loanRepo != nil {
		if loans, err := s.loanRepo.ListByGroup(ctx, groupID, scopedUserID); err == nil {
			for _, l := range loans {
				if l.Type != models.LoanBorrow || l.Status != models.LoanActive || l.PaymentDay == nil {
					continue
				}
				dueDate, ok := resolveNextDueDate(nil, l.PaymentDay, today)
				if !ok {
					continue
				}
				daysUntil := int(dueDate.Sub(today).Hours() / 24)
				if daysUntil >= 0 && daysUntil <= daysAhead {
					amt := l.Principal
					if l.InstallmentAmount != nil && *l.InstallmentAmount > 0 {
						amt = *l.InstallmentAmount
					}
					digest.UpcomingLoanDues = append(digest.UpcomingLoanDues, DigestDueItem{
						Kind:      "LOAN",
						ID:        l.ID,
						Name:      l.Name,
						DueDate:   dueDate.Format("2006-01-02"),
						DaysUntil: daysUntil,
						Amount:    amt,
					})
				}
			}
		}
	}

	digest.HasActionableItems = len(digest.UpcomingCreditDues) > 0 ||
		len(digest.UpcomingLoanDues) > 0 ||
		len(digest.HighUtilizationCards) > 0 ||
		(digest.IsSunday && (digest.MonthlyIncome > 0 || digest.MonthlyExpense > 0))

	return digest, nil
}

func resolveNextDueDate(snapshotDueDate *string, paymentDueDay *int, today time.Time) (time.Time, bool) {
	if snapshotDueDate != nil && strings.TrimSpace(*snapshotDueDate) != "" {
		if parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(*snapshotDueDate), bangkokLoc); err == nil {
			return parsed, true
		}
	}
	if paymentDueDay == nil || *paymentDueDay < 1 || *paymentDueDay > 31 {
		return time.Time{}, false
	}
	day := *paymentDueDay
	lastThis := daysInMonth(today.Year(), int(today.Month()))
	dThis := day
	if dThis > lastThis {
		dThis = lastThis
	}
	candidate := time.Date(today.Year(), today.Month(), dThis, 0, 0, 0, 0, bangkokLoc)
	if candidate.Before(today) {
		nextMonth := today.AddDate(0, 1, 0)
		lastNext := daysInMonth(nextMonth.Year(), int(nextMonth.Month()))
		dNext := day
		if dNext > lastNext {
			dNext = lastNext
		}
		candidate = time.Date(nextMonth.Year(), nextMonth.Month(), dNext, 0, 0, 0, 0, bangkokLoc)
	}
	return candidate, true
}

// FormatDigestTelegramMessage renders a concise Thai Markdown notification for Telegram.
func FormatDigestTelegramMessage(d *GroupDigest) string {
	var sb strings.Builder
	if d.IsSunday {
		sb.WriteString(fmt.Sprintf("📊 *สรุปการเงินประจำสัปดาห์ & แจ้งเตือนครบกำหนด*\n"))
	} else {
		sb.WriteString(fmt.Sprintf("⏰ *แจ้งเตือนครบกำหนดชำระ & สุขภาพการเงิน*\n"))
	}
	sb.WriteString(fmt.Sprintf("👥 กลุ่ม: *%s* | 📅 %s\n", d.GroupName, d.Date))

	if len(d.UpcomingCreditDues) > 0 {
		sb.WriteString("\n💳 *บัตรเครดิต/สินเชื่อใกล้ครบกำหนด:*\n")
		for _, item := range d.UpcomingCreditDues {
			when := fmt.Sprintf("อีก %d วัน (%s)", item.DaysUntil, item.DueDate)
			if item.DaysUntil == 0 {
				when = "วันนี้!"
			}
			sb.WriteString(fmt.Sprintf("• *%s*: ฿%.2f (%s)\n", item.Name, item.Amount, when))
		}
	}

	if len(d.UpcomingLoanDues) > 0 {
		sb.WriteString("\n🏦 *ค่างวดสินเชื่อใกล้ครบกำหนด:*\n")
		for _, item := range d.UpcomingLoanDues {
			when := fmt.Sprintf("อีก %d วัน (%s)", item.DaysUntil, item.DueDate)
			if item.DaysUntil == 0 {
				when = "วันนี้!"
			}
			sb.WriteString(fmt.Sprintf("• *%s*: ฿%.2f (%s)\n", item.Name, item.Amount, when))
		}
	}

	if len(d.HighUtilizationCards) > 0 {
		sb.WriteString("\n⚠️ *เตือนวงเงินบัตรใกล้เต็ม (>=75%%):*\n")
		for _, card := range d.HighUtilizationCards {
			sb.WriteString(fmt.Sprintf("• *%s*: ใช้ไป %.1f%% (฿%.2f / ฿%.2f)\n", card.Name, card.Utilization, card.Balance, card.CreditLimit))
		}
	}

	if d.IsSunday && (d.MonthlyIncome > 0 || d.MonthlyExpense > 0) {
		sb.WriteString(fmt.Sprintf(
			"\n📈 *ภาพรวมเดือนนี้:*\n• รายรับ: ฿%.2f | รายจ่าย: ฿%.2f (%.1f%%)\n• บิลรอจ่ายคงเหลือ: %d รายการ (฿%.2f)",
			d.MonthlyIncome, d.MonthlyExpense, d.SpendingPacePct, d.PendingBillsCount, d.PendingBillsTotal,
		))
	}
	return sb.String()
}

// RunDailyDigestCron scans all linked Telegram groups and broadcasts actionable reminders.
func (s *OpsService) RunDailyDigestCron(ctx context.Context, botToken string, refTime time.Time, dryRun bool) (*DailyDigestCronResponse, error) {
	if s.mcpRepo == nil {
		return nil, fmt.Errorf("mcp repository not configured")
	}
	groups, err := s.mcpRepo.ListLinkedTelegramGroups(ctx)
	if err != nil {
		return nil, err
	}
	ref := refTime.In(bangkokLoc)
	resp := &DailyDigestCronResponse{
		ProcessedAt:   time.Now().UTC().Format(time.RFC3339),
		Date:          ref.Format("2006-01-02"),
		IsSunday:      ref.Weekday() == time.Sunday,
		DryRun:        dryRun,
		GroupsChecked: len(groups),
		Results:       make([]GroupDigest, 0, len(groups)),
	}

	for _, g := range groups {
		digest, dErr := s.BuildGroupDigest(ctx, g.ID, g.Name, "", 3, ref)
		if dErr != nil || digest == nil {
			continue
		}
		if digest.HasActionableItems && !dryRun && botToken != "" {
			msg := FormatDigestTelegramMessage(digest)
			if sendTelegramBotText(ctx, botToken, g.TelegramChatID, msg) {
				digest.TelegramSent = true
				resp.AlertsSent++
			}
		}
		resp.Results = append(resp.Results, *digest)
	}

	return resp, nil
}

func sendTelegramBotText(ctx context.Context, botToken, chatID, text string) bool {
	payload, err := json.Marshal(map[string]string{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	})
	if err != nil {
		return false
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
