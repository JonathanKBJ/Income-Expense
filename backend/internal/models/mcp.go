package models

// ActorContext identifies the authenticated user and active group for an MCP or Telegram request.
type ActorContext struct {
	UserID    string    `json:"userId"`
	Username  string    `json:"username"`
	UserRole  UserRole  `json:"userRole"`
	GroupID   string    `json:"groupId"`
	GroupName string    `json:"groupName"`
	GroupRole GroupRole `json:"groupRole"`
	ChatID    string    `json:"chatId,omitempty"`
	Source    string    `json:"source"` // "telegram", "pat", "jwt"
	Scopes    string    `json:"scopes,omitempty"`
}

// SearchTransactionsRequest filters transactions across or within months.
type SearchTransactionsRequest struct {
	Query     string   `json:"query,omitempty"`
	Month     int      `json:"month,omitempty"`
	Year      int      `json:"year,omitempty"`
	Type      string   `json:"type,omitempty"`
	Status    string   `json:"status,omitempty"`
	Category  string   `json:"category,omitempty"`
	MinAmount *float64 `json:"minAmount,omitempty"`
	MaxAmount *float64 `json:"maxAmount,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}

// CloneMonthRequest copies transactions from a source month/year to a target month/year.
type CloneMonthRequest struct {
	SourceMonth         int      `json:"sourceMonth"`
	SourceYear          int      `json:"sourceYear"`
	TargetMonth         int      `json:"targetMonth"`
	TargetYear          int      `json:"targetYear"`
	TargetGroupID       string   `json:"targetGroupId,omitempty"`
	SkipDuplicates      *bool    `json:"skipDuplicates,omitempty"`
	AutoSyncCreditDues  bool     `json:"autoSyncCreditDues,omitempty"`
	Types               []string `json:"types,omitempty"`
	Categories          []string `json:"categories,omitempty"`
	ExcludeDescriptions []string `json:"excludeDescriptions,omitempty"`
	DryRun              bool     `json:"dryRun,omitempty"`
}

// CloneMonthItemPreview describes one transaction considered during a month clone.
type CloneMonthItemPreview struct {
	Type            TransactionType `json:"type"`
	Category        string          `json:"category"`
	Description     string          `json:"description"`
	Amount          float64         `json:"amount"`
	Date            string          `json:"date"`
	BillingCycle    string          `json:"billingCycle"`
	UserID          string          `json:"userId,omitempty"`
	CreditAccountID *string         `json:"creditAccountId,omitempty"`
	LoanID          *string         `json:"loanId,omitempty"`
	IsDuplicate     bool            `json:"isDuplicate"`
	SyncedAmount    *float64        `json:"syncedAmount,omitempty"`
}

// CloneMonthResult summarizes a month-clone preview or execution.
type CloneMonthResult struct {
	DryRun            bool                    `json:"dryRun"`
	SourceCycle       string                  `json:"sourceCycle"`
	TargetCycle       string                  `json:"targetCycle"`
	TargetGroupID     string                  `json:"targetGroupId"`
	ClonedCount       int                     `json:"clonedCount"`
	SkippedDuplicates int                     `json:"skippedDuplicates"`
	SyncedCreditCount int                     `json:"syncedCreditCount"`
	TotalIncome       float64                 `json:"totalIncome"`
	TotalExpense      float64                 `json:"totalExpense"`
	Items             []CloneMonthItemPreview `json:"items"`
}

// BatchUpdateTransactionItem specifies an update or deletion for a single transaction.
type BatchUpdateTransactionItem struct {
	TransactionID    string         `json:"transactionId,omitempty"`
	MatchDescription string         `json:"matchDescription,omitempty"`
	Amount           *float64       `json:"amount,omitempty"`
	Description      *string        `json:"description,omitempty"`
	Category         *string        `json:"category,omitempty"`
	Date             *string        `json:"date,omitempty"`
	Status           *ExpenseStatus `json:"status,omitempty"`
	PaidAmount       *float64       `json:"paidAmount,omitempty"`
	Delete           bool           `json:"delete,omitempty"`
}

// BatchUpdateTransactionsRequest modifies or deletes multiple transactions within a billing month.
type BatchUpdateTransactionsRequest struct {
	Month               int                          `json:"month"`
	Year                int                          `json:"year"`
	DryRun              bool                         `json:"dryRun,omitempty"`
	AllowWithoutReceipt bool                         `json:"allowWithoutReceipt,omitempty"`
	Updates             []BatchUpdateTransactionItem `json:"updates"`
}

// BatchUpdateDiffItem shows the before/after impact of one batch update or delete item.
type BatchUpdateDiffItem struct {
	TransactionID  string          `json:"transactionId"`
	Description    string          `json:"description"`
	Type           TransactionType `json:"type"`
	Action         string          `json:"action"` // "UPDATE" or "DELETE"
	OldAmount      float64         `json:"oldAmount"`
	NewAmount      float64         `json:"newAmount"`
	Delta          float64         `json:"delta"`
	OldDescription string          `json:"oldDescription,omitempty"`
	NewDescription string          `json:"newDescription,omitempty"`
	OldCategory    string          `json:"oldCategory,omitempty"`
	NewCategory    string          `json:"newCategory,omitempty"`
	OldStatus      *ExpenseStatus  `json:"oldStatus,omitempty"`
	NewStatus      *ExpenseStatus  `json:"newStatus,omitempty"`
	MissingReceipt bool            `json:"missingReceipt,omitempty"`
	AnomalyWarning string          `json:"anomalyWarning,omitempty"`
}

// BatchUpdateTransactionsResult summarizes a batch update/delete preview or execution.
type BatchUpdateTransactionsResult struct {
	DryRun              bool                  `json:"dryRun"`
	Month               int                   `json:"month"`
	Year                int                   `json:"year"`
	UpdatedCount        int                   `json:"updatedCount"`
	DeletedCount        int                   `json:"deletedCount"`
	NetBalanceImpact    float64               `json:"netBalanceImpact"`
	Changes             []BatchUpdateDiffItem `json:"changes"`
	Warnings            []string              `json:"warnings,omitempty"`
	MissingReceiptCount int                   `json:"missingReceiptCount,omitempty"`
	MissingReceiptItems []string              `json:"missingReceiptItems,omitempty"`
}

// MatchSlipRequest carries slip metadata extracted from an image or prompt for bill matching.
type MatchSlipRequest struct {
	Amount        float64 `json:"amount"`
	RecipientName string  `json:"recipientName,omitempty"`
	RecipientBank string  `json:"recipientBank,omitempty"`
	Memo          string  `json:"memo,omitempty"`
	Date          string  `json:"date,omitempty"`
	RefNo         string  `json:"refNo,omitempty"`
	Caption       string  `json:"caption,omitempty"`
	Month         int     `json:"month,omitempty"`
	Year          int     `json:"year,omitempty"`
}

// SlipMatchCandidate represents one candidate pending bill matched against a slip.
type SlipMatchCandidate struct {
	TransactionID   string   `json:"transactionId"`
	Description     string   `json:"description"`
	Category        string   `json:"category"`
	Amount          float64  `json:"amount"`
	PaidAmount      float64  `json:"paidAmount"`
	RemainingAmount float64  `json:"remainingAmount"`
	Date            string   `json:"date"`
	BillingCycle    string   `json:"billingCycle,omitempty"`
	CreditAccountID *string  `json:"creditAccountId,omitempty"`
	LoanID          *string  `json:"loanId,omitempty"`
	Score           int      `json:"score"`
	Confidence      string   `json:"confidence"` // "HIGH", "MEDIUM", "LOW"
	AmountDiff      float64  `json:"amountDiff"` // slipAmount - remainingAmount
	Reasons         []string `json:"reasons"`
}

// SlipMatchComboCandidate represents a multi-bill subset-sum match for one combined slip transfer.
type SlipMatchComboCandidate struct {
	TransactionIDs []string `json:"transactionIds"`
	Descriptions   []string `json:"descriptions"`
	CombinedAmount float64  `json:"combinedAmount"`
	AmountDiff     float64  `json:"amountDiff"`
	Score          int      `json:"score"`
	Reason         string   `json:"reason"`
}

// MatchSlipResponse returns ranked bill candidates and duplicate/alias context for a slip.
type MatchSlipResponse struct {
	IsDuplicateSlip        bool                      `json:"isDuplicateSlip"`
	DuplicateTransactionID string                    `json:"duplicateTransactionId,omitempty"`
	Candidates             []SlipMatchCandidate      `json:"candidates"`
	MultiBillCandidates    []SlipMatchComboCandidate `json:"multiBillCandidates,omitempty"`
	LearnedAlias           *PayeeAlias               `json:"learnedAlias,omitempty"`
}

// PayeeAlias maps a normalized bank slip payee name to an expense description or account.
type PayeeAlias struct {
	ID                string  `json:"id"`
	GroupID           string  `json:"groupId"`
	NormalizedPayee   string  `json:"normalizedPayee"`
	RawPayee          string  `json:"rawPayee"`
	BankName          string  `json:"bankName"`
	TargetDescription string  `json:"targetDescription"`
	TargetCategory    string  `json:"targetCategory"`
	CreditAccountID   *string `json:"creditAccountId,omitempty"`
	LoanID            *string `json:"loanId,omitempty"`
	HitCount          int     `json:"hitCount"`
	LastUsedAt        string  `json:"lastUsedAt"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         string  `json:"updatedAt"`
}

// PendingAction represents a staged Tier-2 mutation waiting for user confirmation.
type PendingAction struct {
	ID          string `json:"id"`
	GroupID     string `json:"groupId"`
	UserID      string `json:"userId"`
	ChatID      string `json:"chatId"`
	ToolName    string `json:"toolName"`
	PayloadJSON string `json:"payloadJson"`
	PreviewText string `json:"previewText"`
	Status      string `json:"status"`
	ExpiresAt   string `json:"expiresAt"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// TelegramChatMessage stores one compact turn of conversation history.
type TelegramChatMessage struct {
	Role      string `json:"role"` // "user" or "assistant"
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}

// TelegramChatMemory holds recent conversation turns and active group selection for a Telegram user/chat.
type TelegramChatMemory struct {
	ChatID        string                `json:"chatId"`
	UserID        string                `json:"userId"`
	ActiveGroupID *string               `json:"activeGroupId,omitempty"`
	Messages      []TelegramChatMessage `json:"messages"`
	UpdatedAt     string                `json:"updatedAt"`
}

// MCPToken represents a Personal Access Token for external MCP clients (e.g. ChatGPT Business, Claude, Antigravity).
type MCPToken struct {
	ID         string  `json:"id"`
	UserID     string  `json:"userId"`
	GroupID    string  `json:"groupId"`
	Name       string  `json:"name"`
	Scopes     string  `json:"scopes"`
	LastUsedAt *string `json:"lastUsedAt,omitempty"`
	RevokedAt  *string `json:"revokedAt,omitempty"`
	CreatedAt  string  `json:"createdAt"`
}

// CreateMCPTokenRequest creates a new MCP Personal Access Token.
type CreateMCPTokenRequest struct {
	Name   string `json:"name"`
	Scopes string `json:"scopes,omitempty"`
}

// CreateMCPTokenResponse returns the newly minted raw token once.
type CreateMCPTokenResponse struct {
	Token     string   `json:"token"`
	TokenInfo MCPToken `json:"tokenInfo"`
}
