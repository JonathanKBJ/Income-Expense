package models

import "database/sql"

// TransactionType represents the kind of financial transaction.
type TransactionType string

const (
	TypeIncome  TransactionType = "INCOME"
	TypeExpense TransactionType = "EXPENSE"
)

// ExpenseStatus represents the payment status of an expense.
type ExpenseStatus string

const (
	StatusPending ExpenseStatus = "PENDING"
	StatusPaid    ExpenseStatus = "PAID"
)

// Transaction is the core domain model representing a financial transaction.
// For INCOME transactions: Status and PaidAmount are always nil/null.
// For EXPENSE transactions: Status is required (PENDING/PAID), PaidAmount >= 0.
type Transaction struct {
	ID                  string          `json:"id"`
	Type                TransactionType `json:"type"`
	Category            string          `json:"category"`
	Description         string          `json:"description"`
	Amount              float64         `json:"amount"`
	Date                string          `json:"date"`        // YYYY-MM-DD
	Status              *ExpenseStatus  `json:"status"`      // nil for INCOME
	PaidAmount          *float64        `json:"paidAmount"`  // nil for INCOME
	GroupID             *string         `json:"groupId"`     // Owner group
	UserID              *string         `json:"userId"`      // Wallet owner (manually selectable)
	CreatedByID         *string         `json:"createdById"` // Who recorded this (always JWT user)
	ReceiptImage        *string         `json:"receiptImage"`
	BillingCycle        *string         `json:"billingCycle,omitempty"`
	CreditAccountID     *string         `json:"creditAccountId,omitempty"`
	LoanID              *string         `json:"loanId,omitempty"`
	CreditPostingStatus string          `json:"creditPostingStatus,omitempty"` // response-only; split credit is recorded separately
	CreatedByUsername   *string         `json:"createdByUsername,omitempty"`   // recorder username
	OwnerUsername       *string         `json:"ownerUsername,omitempty"`       // wallet owner username
	CreatedAt           string          `json:"createdAt"`
	UpdatedAt           string          `json:"updatedAt"`
}

// TransactionRow is used for scanning database rows where nullable fields
// are represented as sql.Null* types.
type TransactionRow struct {
	ID                string
	Type              string
	Category          string
	Description       string
	Amount            float64
	Date              string
	Status            sql.NullString
	PaidAmount        sql.NullFloat64
	GroupID           sql.NullString
	UserID            sql.NullString
	CreatedByID       sql.NullString
	ReceiptImage      sql.NullString
	BillingCycle      sql.NullString
	CreditAccountID   sql.NullString
	LoanID            sql.NullString
	CreatedByUsername sql.NullString
	OwnerUsername     sql.NullString
	CreatedAt         string
	UpdatedAt         string
}

// ToTransaction converts a database row representation to the domain model.
func (r *TransactionRow) ToTransaction() Transaction {
	t := Transaction{
		ID:          r.ID,
		Type:        TransactionType(r.Type),
		Category:    r.Category,
		Description: r.Description,
		Amount:      r.Amount,
		Date:        r.Date,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}

	if r.Status.Valid {
		val := ExpenseStatus(r.Status.String)
		t.Status = &val
	}

	if r.PaidAmount.Valid {
		val := r.PaidAmount.Float64
		t.PaidAmount = &val
	}

	if r.GroupID.Valid {
		val := r.GroupID.String
		t.GroupID = &val
	}

	if r.UserID.Valid {
		val := r.UserID.String
		t.UserID = &val
	}

	if r.ReceiptImage.Valid {
		val := r.ReceiptImage.String
		t.ReceiptImage = &val
	}

	if r.CreatedByID.Valid {
		val := r.CreatedByID.String
		t.CreatedByID = &val
	}

	if r.CreatedByUsername.Valid {
		val := r.CreatedByUsername.String
		t.CreatedByUsername = &val
	}

	if r.OwnerUsername.Valid {
		val := r.OwnerUsername.String
		t.OwnerUsername = &val
	}
	if r.BillingCycle.Valid && r.BillingCycle.String != "" {
		val := r.BillingCycle.String
		t.BillingCycle = &val
	}
	if r.CreditAccountID.Valid && r.CreditAccountID.String != "" {
		val := r.CreditAccountID.String
		t.CreditAccountID = &val
	}
	if r.LoanID.Valid && r.LoanID.String != "" {
		val := r.LoanID.String
		t.LoanID = &val
	}
	return t
}

// --- Request / Response DTOs ---

// CreateTransactionRequest is the payload for POST /api/transactions.
type CreateTransactionRequest struct {
	Type            TransactionType `json:"type"`
	Category        string          `json:"category"`
	Description     string          `json:"description"`
	Amount          float64         `json:"amount"`
	Date            string          `json:"date"`
	Status          *ExpenseStatus  `json:"status,omitempty"`
	PaidAmount      *float64        `json:"paidAmount,omitempty"`
	UserID          *string         `json:"userId,omitempty"` // Optional: override wallet owner (must be group member)
	ReceiptImage    *string         `json:"receiptImage,omitempty"`
	BillingCycle    *string         `json:"billingCycle,omitempty"`
	CreditAccountID *string         `json:"creditAccountId,omitempty"`
	LoanID          *string         `json:"loanId,omitempty"`
}

// UpdateTransactionRequest is the payload for PATCH /api/transactions/{id}.
type UpdateTransactionRequest struct {
	Amount          *float64       `json:"amount,omitempty"`
	Date            *string        `json:"date,omitempty"`
	Category        *string        `json:"category,omitempty"`
	Description     *string        `json:"description,omitempty"`
	BillingCycle    *string        `json:"billingCycle,omitempty"`
	Status          *ExpenseStatus `json:"status,omitempty"`
	PaidAmount      *float64       `json:"paidAmount,omitempty"`
	UserID          *string        `json:"userId,omitempty"` // Optional: change wallet owner (must be group member)
	ReceiptImage        *string        `json:"receiptImage,omitempty"`
	CreditAccountID     *string        `json:"creditAccountId,omitempty"`
	LoanID              *string        `json:"loanId,omitempty"`
	AllowWithoutReceipt bool           `json:"-"` // Internal MCP opt-in flag; ignored by Web REST JSON
}

// TransactionSummary holds aggregated dashboard metrics for a given month.
type TransactionSummary struct {
	TotalIncome  float64 `json:"totalIncome"`
	TotalPaid    float64 `json:"totalPaid"`
	TotalPending float64 `json:"totalPending"`
}

// TransactionsResponse is the envelope for GET /api/transactions.
type TransactionsResponse struct {
	Transactions []Transaction      `json:"transactions"`
	Summary      TransactionSummary `json:"summary"`
}

// ErrorResponse is a standard error payload returned by the API.
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// AnnualSummaryResponse is the payload for GET /api/transactions/annual.
type AnnualSummaryResponse struct {
	Year         int               `json:"year"`
	TotalIncome  float64           `json:"totalIncome"`
	TotalExpense float64           `json:"totalExpense"` // totalPaid + totalPending
	NetBalance   float64           `json:"netBalance"`   // totalIncome - totalExpense
	MonthlyData  []MonthlySummary  `json:"monthlyData"`
	CategoryData []CategorySummary `json:"categoryData"`
}

type MonthlySummary struct {
	Month   int     `json:"month"` // 1-12
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type CategorySummary struct {
	Category string          `json:"category"`
	Type     TransactionType `json:"type"` // INCOME or EXPENSE
	Amount   float64         `json:"amount"`
}

// WalletMemberSummary holds per-member wallet metrics, calculated by user_id (wallet owner).
type WalletMemberSummary struct {
	UserID       string  `json:"userId"`
	Username     string  `json:"username"`
	TotalIncome  float64 `json:"totalIncome"`
	TotalExpense float64 `json:"totalExpense"` // all expenses (paid + pending)
	TotalPaid    float64 `json:"totalPaid"`    // paid expenses only
	TotalPending float64 `json:"totalPending"` // pending expenses only
	NetBalance   float64 `json:"netBalance"`   // totalIncome - totalExpense
}

// CompactTransaction is a lightweight transaction for MoM comparison.
// Excludes receipt_image (base64 blob), status, paid_amount, timestamps, and usernames.
type CompactTransaction struct {
	ID          string          `json:"id"`
	Type        TransactionType `json:"type"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Amount      float64         `json:"amount"`
	UserID      *string         `json:"userId"`
}

// CompactTransactionsResponse is the envelope for compact transaction queries.
type CompactTransactionsResponse struct {
	Transactions []CompactTransaction `json:"transactions"`
}

// WalletSummaryResponse is the envelope for GET /api/transactions/wallet-summary.
type WalletSummaryResponse struct {
	Month      int                   `json:"month"`
	Year       int                   `json:"year"`
	Members    []WalletMemberSummary `json:"members"`
	GroupTotal WalletMemberSummary   `json:"groupTotal"` // aggregated across all members
}
