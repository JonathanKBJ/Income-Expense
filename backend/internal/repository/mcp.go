package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"expense-tracker/internal/models"

	"github.com/google/uuid"
)

// MCPRepository handles persistence for MCP auth tokens, payee aliases,
// slip reference deduplication, pending Tier-2 confirmation actions,
// Telegram conversation memory, and flexible transaction queries.
type MCPRepository struct {
	db *sql.DB
}

// NewMCPRepository creates a new MCPRepository.
func NewMCPRepository(db *sql.DB) *MCPRepository {
	return &MCPRepository{db: db}
}

// ResolveTelegramActor resolves a Telegram user/chat pair into an authenticated ActorContext.
// For private chats (positive chat ID), it prefers the user's active_group_id stored in
// telegram_chat_memory if the user is still a member of that group.
func (r *MCPRepository) ResolveTelegramActor(ctx context.Context, telegramUserID, telegramChatID string) (*models.ActorContext, error) {
	if telegramUserID == "" {
		return nil, errors.New("telegramUserId is required")
	}

	var userID, username, userRole, userStatus string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, username, role, status
		FROM users
		WHERE telegram_user_id = ?
	`, telegramUserID).Scan(&userID, &username, &userRole, &userStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("telegram account is not linked; please generate a /link code from the web app Group page")
		}
		return nil, fmt.Errorf("failed to resolve telegram user: %w", err)
	}
	if models.UserStatus(userStatus) != models.StatusActive {
		return nil, errors.New("user account is inactive")
	}

	var groupID, groupName string
	isPrivateChat := telegramChatID != "" && !strings.HasPrefix(telegramChatID, "-")

	// 1. In DM/private chat, prefer user's switched active_group_id if still a valid member
	if isPrivateChat {
		var savedGroupID sql.NullString
		_ = r.db.QueryRowContext(ctx, `
			SELECT active_group_id FROM telegram_chat_memory
			WHERE chat_id = ? AND user_id = ?
		`, telegramChatID, userID).Scan(&savedGroupID)
		if savedGroupID.Valid && savedGroupID.String != "" {
			var roleCheck string
			if err := r.db.QueryRowContext(ctx, `
				SELECT gm.role, g.name
				FROM group_members gm
				JOIN groups g ON g.id = gm.group_id
				WHERE gm.group_id = ? AND gm.user_id = ?
			`, savedGroupID.String, userID).Scan(&roleCheck, &groupName); err == nil {
				groupID = savedGroupID.String
			}
		}
	}

	// 2. Otherwise resolve by linked group telegram_chat_id
	if groupID == "" && telegramChatID != "" {
		_ = r.db.QueryRowContext(ctx, `
			SELECT id, name FROM groups WHERE telegram_chat_id = ?
		`, telegramChatID).Scan(&groupID, &groupName)
	}

	// 3. Fallback to user's primary group (first membership)
	if groupID == "" {
		err = r.db.QueryRowContext(ctx, `
			SELECT g.id, g.name
			FROM groups g
			JOIN group_members gm ON g.id = gm.group_id
			WHERE gm.user_id = ?
			ORDER BY g.created_at ASC
			LIMIT 1
		`, userID).Scan(&groupID, &groupName)
		if err != nil {
			return nil, errors.New("no group found for this telegram user")
		}
	}

	// Enforce actual group membership and fetch role
	var groupRole string
	err = r.db.QueryRowContext(ctx, `
		SELECT role FROM group_members WHERE group_id = ? AND user_id = ?
	`, groupID, userID).Scan(&groupRole)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("telegram user is not a member of the linked group")
		}
		return nil, fmt.Errorf("failed to resolve group membership: %w", err)
	}

	return &models.ActorContext{
		UserID:    userID,
		Username:  username,
		UserRole:  models.UserRole(userRole),
		GroupID:   groupID,
		GroupName: groupName,
		GroupRole: models.GroupRole(groupRole),
		ChatID:    telegramChatID,
		Source:    "telegram",
	}, nil
}

// HashToken computes the SHA-256 hex digest of a raw MCP personal access token.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// CreatePAT generates and persists a new Personal Access Token for external MCP clients.
func (r *MCPRepository) CreatePAT(ctx context.Context, userID, groupID, name, scopes string) (*models.CreateMCPTokenResponse, error) {
	if strings.TrimSpace(name) == "" {
		name = "MCP Client Token"
	}
	if strings.TrimSpace(scopes) == "" {
		scopes = "read,write"
	}

	rawBytes := make([]byte, 24)
	if _, err := rand.Read(rawBytes); err != nil {
		return nil, fmt.Errorf("failed to generate random token: %w", err)
	}
	rawToken := "ie_mcp_" + hex.EncodeToString(rawBytes)
	tokenHash := HashToken(rawToken)
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mcp_api_tokens (id, user_id, group_id, name, token_hash, scopes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, userID, groupID, strings.TrimSpace(name), tokenHash, strings.TrimSpace(scopes), now)
	if err != nil {
		return nil, fmt.Errorf("failed to create mcp token: %w", err)
	}

	return &models.CreateMCPTokenResponse{
		Token: rawToken,
		TokenInfo: models.MCPToken{
			ID:        id,
			UserID:    userID,
			GroupID:   groupID,
			Name:      strings.TrimSpace(name),
			Scopes:    strings.TrimSpace(scopes),
			CreatedAt: now,
		},
	}, nil
}

// ResolvePATActor authenticates an external MCP client using a Personal Access Token.
func (r *MCPRepository) ResolvePATActor(ctx context.Context, rawToken string) (*models.ActorContext, error) {
	tokenHash := HashToken(rawToken)
	var tokenID, userID, groupID, scopes string
	var revokedAt sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, group_id, scopes, revoked_at
		FROM mcp_api_tokens
		WHERE token_hash = ?
	`, tokenHash).Scan(&tokenID, &userID, &groupID, &scopes, &revokedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invalid mcp access token")
		}
		return nil, fmt.Errorf("failed to lookup mcp token: %w", err)
	}
	if revokedAt.Valid && revokedAt.String != "" {
		return nil, errors.New("mcp access token has been revoked")
	}

	var username, userRole, userStatus, groupName, groupRole string
	err = r.db.QueryRowContext(ctx, `
		SELECT u.username, u.role, u.status, g.name, gm.role
		FROM users u
		JOIN group_members gm ON gm.user_id = u.id
		JOIN groups g ON g.id = gm.group_id
		WHERE u.id = ? AND g.id = ?
	`, userID, groupID).Scan(&username, &userRole, &userStatus, &groupName, &groupRole)
	if err != nil {
		return nil, errors.New("token user or group membership no longer valid")
	}
	if models.UserStatus(userStatus) != models.StatusActive {
		return nil, errors.New("user account is inactive")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = r.db.ExecContext(ctx, `UPDATE mcp_api_tokens SET last_used_at = ? WHERE id = ?`, now, tokenID)

	return &models.ActorContext{
		UserID:    userID,
		Username:  username,
		UserRole:  models.UserRole(userRole),
		GroupID:   groupID,
		GroupName: groupName,
		GroupRole: models.GroupRole(groupRole),
		Source:    "pat",
		Scopes:    scopes,
	}, nil
}

// ResolveActorByIDs builds an ActorContext from verified JWT claims (userID + groupID).
func (r *MCPRepository) ResolveActorByIDs(ctx context.Context, userID, groupID string) (*models.ActorContext, error) {
	if userID == "" || groupID == "" {
		return nil, errors.New("userId and groupId are required")
	}
	var username, userRole, userStatus, groupName, groupRole string
	err := r.db.QueryRowContext(ctx, `
		SELECT u.username, u.role, u.status, g.name, gm.role
		FROM users u
		JOIN group_members gm ON gm.user_id = u.id
		JOIN groups g ON g.id = gm.group_id
		WHERE u.id = ? AND g.id = ?
	`, userID, groupID).Scan(&username, &userRole, &userStatus, &groupName, &groupRole)
	if err != nil {
		return nil, errors.New("user or group membership not found")
	}
	if models.UserStatus(userStatus) != models.StatusActive {
		return nil, errors.New("user account is inactive")
	}

	return &models.ActorContext{
		UserID:    userID,
		Username:  username,
		UserRole:  models.UserRole(userRole),
		GroupID:   groupID,
		GroupName: groupName,
		GroupRole: models.GroupRole(groupRole),
		Source:    "jwt",
	}, nil
}

// ListPATs returns all MCP tokens created by the user in the active group (without hashes).
func (r *MCPRepository) ListPATs(ctx context.Context, userID, groupID string) ([]models.MCPToken, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, group_id, name, scopes, last_used_at, revoked_at, created_at
		FROM mcp_api_tokens
		WHERE user_id = ? AND group_id = ?
		ORDER BY created_at DESC
	`, userID, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list mcp tokens: %w", err)
	}
	defer rows.Close()

	tokens := make([]models.MCPToken, 0)
	for rows.Next() {
		var tok models.MCPToken
		var lastUsed, revokedAt sql.NullString
		if err := rows.Scan(&tok.ID, &tok.UserID, &tok.GroupID, &tok.Name, &tok.Scopes, &lastUsed, &revokedAt, &tok.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan mcp token: %w", err)
		}
		if lastUsed.Valid {
			v := lastUsed.String
			tok.LastUsedAt = &v
		}
		if revokedAt.Valid {
			v := revokedAt.String
			tok.RevokedAt = &v
		}
		tokens = append(tokens, tok)
	}
	return tokens, rows.Err()
}

// RevokePAT marks an MCP token as revoked.
func (r *MCPRepository) RevokePAT(ctx context.Context, id, userID, groupID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, `
		UPDATE mcp_api_tokens
		SET revoked_at = ?
		WHERE id = ? AND user_id = ? AND group_id = ? AND revoked_at IS NULL
	`, now, id, userID, groupID)
	if err != nil {
		return fmt.Errorf("failed to revoke mcp token: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("mcp token not found or already revoked")
	}
	return nil
}

// SearchTransactions searches group transactions across or within months without heavy receipt blobs.
func (r *MCPRepository) SearchTransactions(ctx context.Context, groupID string, req models.SearchTransactionsRequest) ([]models.Transaction, error) {
	where := []string{"t.group_id = ?"}
	args := []interface{}{groupID}

	if req.Month >= 1 && req.Month <= 12 && req.Year >= 2000 && req.Year <= 2100 {
		cycle := fmt.Sprintf("%04d-%02d", req.Year, req.Month)
		where = append(where, "COALESCE(t.billing_cycle, strftime('%Y-%m', t.date)) = ?")
		args = append(args, cycle)
	} else if req.Year >= 2000 && req.Year <= 2100 {
		where = append(where, "COALESCE(t.billing_cycle, strftime('%Y-%m', t.date)) LIKE ?")
		args = append(args, fmt.Sprintf("%04d-%%", req.Year))
	}

	if strings.TrimSpace(req.Query) != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(req.Query)) + "%"
		where = append(where, "(LOWER(t.description) LIKE ? OR LOWER(t.category) LIKE ?)")
		args = append(args, like, like)
	}

	if req.Type != "" {
		where = append(where, "t.type = ?")
		args = append(args, strings.ToUpper(req.Type))
	}

	if req.Status != "" {
		where = append(where, "t.status = ?")
		args = append(args, strings.ToUpper(req.Status))
	}

	if req.Category != "" {
		where = append(where, "LOWER(t.category) = LOWER(?)")
		args = append(args, strings.TrimSpace(req.Category))
	}

	if req.MinAmount != nil {
		where = append(where, "t.amount >= ?")
		args = append(args, *req.MinAmount)
	}

	if req.MaxAmount != nil {
		where = append(where, "t.amount <= ?")
		args = append(args, *req.MaxAmount)
	}

	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT t.id, t.type, t.category, t.description, t.amount, t.date,
		       t.status, t.paid_amount, t.group_id, t.user_id, t.created_by, NULL as receipt_image,
		       t.billing_cycle, t.credit_account_id, t.loan_id,
		       rec_u.username as created_by_username,
		       own_u.username as owner_username,
		       t.created_at, t.updated_at
		FROM transactions t
		LEFT JOIN users rec_u ON t.created_by = rec_u.id
		LEFT JOIN users own_u ON t.user_id = own_u.id
		WHERE %s
		ORDER BY t.date DESC, t.created_at DESC
		LIMIT ?
	`, strings.Join(where, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search transactions: %w", err)
	}
	defer rows.Close()

	results := make([]models.Transaction, 0)
	for rows.Next() {
		var row models.TransactionRow
		if err := rows.Scan(
			&row.ID, &row.Type, &row.Category, &row.Description, &row.Amount, &row.Date,
			&row.Status, &row.PaidAmount, &row.GroupID, &row.UserID, &row.CreatedByID, &row.ReceiptImage,
			&row.BillingCycle, &row.CreditAccountID, &row.LoanID,
			&row.CreatedByUsername, &row.OwnerUsername,
			&row.CreatedAt, &row.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan searched transaction: %w", err)
		}
		results = append(results, row.ToTransaction())
	}
	return results, rows.Err()
}

// ListPendingBillsDetailed fetches pending expense bills for a group (optionally filtered by billing cycle).
func (r *MCPRepository) ListPendingBillsDetailed(ctx context.Context, groupID string, month, year, limit int) ([]models.Transaction, error) {
	if limit <= 0 || limit > 100 {
		limit = 60
	}

	where := []string{"t.group_id = ?", "t.type = 'EXPENSE'", "t.status = 'PENDING'"}
	args := []interface{}{groupID}
	if month >= 1 && month <= 12 && year >= 2000 && year <= 2100 {
		cycle := fmt.Sprintf("%04d-%02d", year, month)
		where = append(where, "COALESCE(t.billing_cycle, strftime('%Y-%m', t.date)) = ?")
		args = append(args, cycle)
	}
	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT t.id, t.type, t.category, t.description, t.amount, t.date,
		       t.status, t.paid_amount, t.group_id, t.user_id, t.created_by, NULL as receipt_image,
		       t.billing_cycle, t.credit_account_id, t.loan_id,
		       rec_u.username as created_by_username,
		       own_u.username as owner_username,
		       t.created_at, t.updated_at
		FROM transactions t
		LEFT JOIN users rec_u ON t.created_by = rec_u.id
		LEFT JOIN users own_u ON t.user_id = own_u.id
		WHERE %s
		ORDER BY t.date DESC, t.created_at DESC
		LIMIT ?
	`, strings.Join(where, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending bills: %w", err)
	}
	defer rows.Close()

	bills := make([]models.Transaction, 0)
	for rows.Next() {
		var row models.TransactionRow
		if err := rows.Scan(
			&row.ID, &row.Type, &row.Category, &row.Description, &row.Amount, &row.Date,
			&row.Status, &row.PaidAmount, &row.GroupID, &row.UserID, &row.CreatedByID, &row.ReceiptImage,
			&row.BillingCycle, &row.CreditAccountID, &row.LoanID,
			&row.CreatedByUsername, &row.OwnerUsername,
			&row.CreatedAt, &row.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan pending bill: %w", err)
		}
		bills = append(bills, row.ToTransaction())
	}
	return bills, rows.Err()
}

// UpsertPayeeAlias inserts or updates a learned payee alias for a group.
func (r *MCPRepository) UpsertPayeeAlias(ctx context.Context, alias *models.PayeeAlias) (*models.PayeeAlias, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if alias.ID == "" {
		alias.ID = uuid.New().String()
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payee_aliases (
			id, group_id, normalized_payee, raw_payee, bank_name,
			target_description, target_category, credit_account_id, loan_id,
			hit_count, last_used_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT(group_id, normalized_payee) DO UPDATE SET
			raw_payee = CASE WHEN excluded.raw_payee <> '' THEN excluded.raw_payee ELSE payee_aliases.raw_payee END,
			bank_name = CASE WHEN excluded.bank_name <> '' THEN excluded.bank_name ELSE payee_aliases.bank_name END,
			target_description = excluded.target_description,
			target_category = CASE WHEN excluded.target_category <> '' THEN excluded.target_category ELSE payee_aliases.target_category END,
			credit_account_id = COALESCE(excluded.credit_account_id, payee_aliases.credit_account_id),
			loan_id = COALESCE(excluded.loan_id, payee_aliases.loan_id),
			hit_count = payee_aliases.hit_count + 1,
			last_used_at = excluded.last_used_at,
			updated_at = excluded.updated_at
	`, alias.ID, alias.GroupID, alias.NormalizedPayee, alias.RawPayee, alias.BankName,
		alias.TargetDescription, alias.TargetCategory, alias.CreditAccountID, alias.LoanID,
		now, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert payee alias: %w", err)
	}

	return r.FindPayeeAlias(ctx, alias.GroupID, alias.NormalizedPayee)
}

// FindPayeeAlias looks up a learned payee alias by normalized payee string.
func (r *MCPRepository) FindPayeeAlias(ctx context.Context, groupID, normalizedPayee string) (*models.PayeeAlias, error) {
	var a models.PayeeAlias
	var creditAccID, loanID sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, group_id, normalized_payee, raw_payee, bank_name,
		       target_description, target_category, credit_account_id, loan_id,
		       hit_count, last_used_at, created_at, updated_at
		FROM payee_aliases
		WHERE group_id = ? AND normalized_payee = ?
	`, groupID, normalizedPayee).Scan(
		&a.ID, &a.GroupID, &a.NormalizedPayee, &a.RawPayee, &a.BankName,
		&a.TargetDescription, &a.TargetCategory, &creditAccID, &loanID,
		&a.HitCount, &a.LastUsedAt, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find payee alias: %w", err)
	}
	if creditAccID.Valid && creditAccID.String != "" {
		v := creditAccID.String
		a.CreditAccountID = &v
	}
	if loanID.Valid && loanID.String != "" {
		v := loanID.String
		a.LoanID = &v
	}
	return &a, nil
}

// ListPayeeAliases lists all learned payee aliases for a group.
func (r *MCPRepository) ListPayeeAliases(ctx context.Context, groupID string) ([]models.PayeeAlias, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, group_id, normalized_payee, raw_payee, bank_name,
		       target_description, target_category, credit_account_id, loan_id,
		       hit_count, last_used_at, created_at, updated_at
		FROM payee_aliases
		WHERE group_id = ?
		ORDER BY hit_count DESC, last_used_at DESC
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list payee aliases: %w", err)
	}
	defer rows.Close()

	aliases := make([]models.PayeeAlias, 0)
	for rows.Next() {
		var a models.PayeeAlias
		var creditAccID, loanID sql.NullString
		if err := rows.Scan(
			&a.ID, &a.GroupID, &a.NormalizedPayee, &a.RawPayee, &a.BankName,
			&a.TargetDescription, &a.TargetCategory, &creditAccID, &loanID,
			&a.HitCount, &a.LastUsedAt, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan payee alias: %w", err)
		}
		if creditAccID.Valid && creditAccID.String != "" {
			v := creditAccID.String
			a.CreditAccountID = &v
		}
		if loanID.Valid && loanID.String != "" {
			v := loanID.String
			a.LoanID = &v
		}
		aliases = append(aliases, a)
	}
	return aliases, rows.Err()
}

// DeletePayeeAlias deletes a payee alias by ID within the group.
func (r *MCPRepository) DeletePayeeAlias(ctx context.Context, groupID, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM payee_aliases WHERE id = ? AND group_id = ?`, id, groupID)
	if err != nil {
		return fmt.Errorf("failed to delete payee alias: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("payee alias not found")
	}
	return nil
}

// HasSlipReference checks if a slip reference key has already been used in this group.
func (r *MCPRepository) HasSlipReference(ctx context.Context, groupID, refKey string) (string, bool, error) {
	if strings.TrimSpace(refKey) == "" {
		return "", false, nil
	}
	var txID string
	err := r.db.QueryRowContext(ctx, `
		SELECT transaction_id FROM slip_references WHERE group_id = ? AND ref_key = ?
	`, groupID, strings.TrimSpace(refKey)).Scan(&txID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to check slip reference: %w", err)
	}
	return txID, true, nil
}

// RecordSlipReference records a slip reference number after a payment is confirmed.
func (r *MCPRepository) RecordSlipReference(ctx context.Context, groupID, refKey, txID string, amount float64) error {
	if strings.TrimSpace(refKey) == "" {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO slip_references (id, group_id, ref_key, transaction_id, amount, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, uuid.New().String(), groupID, strings.TrimSpace(refKey), txID, amount, now)
	return err
}

// CreatePendingAction persists a staged Tier-2 mutation waiting for confirmation (15-min TTL).
func (r *MCPRepository) CreatePendingAction(ctx context.Context, groupID, userID, chatID, toolName, payloadJSON, previewText string) (*models.PendingAction, error) {
	idBytes := make([]byte, 8)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("failed to generate pending action id: %w", err)
	}
	id := hex.EncodeToString(idBytes)
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)
	expiresAtStr := now.Add(15 * time.Minute).Format(time.RFC3339)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mcp_pending_actions (id, group_id, user_id, chat_id, tool_name, payload_json, preview_text, status, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'PENDING', ?, ?, ?)
	`, id, groupID, userID, chatID, toolName, payloadJSON, previewText, expiresAtStr, nowStr, nowStr)
	if err != nil {
		return nil, fmt.Errorf("failed to stage pending action: %w", err)
	}

	return &models.PendingAction{
		ID:          id,
		GroupID:     groupID,
		UserID:      userID,
		ChatID:      chatID,
		ToolName:    toolName,
		PayloadJSON: payloadJSON,
		PreviewText: previewText,
		Status:      "PENDING",
		ExpiresAt:   expiresAtStr,
		CreatedAt:   nowStr,
		UpdatedAt:   nowStr,
	}, nil
}

// GetPendingAction fetches a staged pending action by ID and group ID.
func (r *MCPRepository) GetPendingAction(ctx context.Context, id, groupID string) (*models.PendingAction, error) {
	var act models.PendingAction
	err := r.db.QueryRowContext(ctx, `
		SELECT id, group_id, user_id, chat_id, tool_name, payload_json, preview_text, status, expires_at, created_at, updated_at
		FROM mcp_pending_actions
		WHERE id = ? AND group_id = ?
	`, id, groupID).Scan(
		&act.ID, &act.GroupID, &act.UserID, &act.ChatID, &act.ToolName,
		&act.PayloadJSON, &act.PreviewText, &act.Status, &act.ExpiresAt,
		&act.CreatedAt, &act.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch pending action: %w", err)
	}
	return &act, nil
}

// UpdatePendingActionStatus updates the status of a staged action atomically from PENDING.
func (r *MCPRepository) UpdatePendingActionStatus(ctx context.Context, id, groupID, newStatus string) (bool, error) {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, `
		UPDATE mcp_pending_actions
		SET status = ?, updated_at = ?
		WHERE id = ? AND group_id = ? AND status = 'PENDING'
	`, newStatus, nowStr, id, groupID)
	if err != nil {
		return false, fmt.Errorf("failed to update pending action status: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RevertPendingActionToPending reverts a claimed CONFIRMED action back to PENDING
// when execution fails prior to applying any mutations.
func (r *MCPRepository) RevertPendingActionToPending(ctx context.Context, id, groupID string) error {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `
		UPDATE mcp_pending_actions
		SET status = 'PENDING', updated_at = ?
		WHERE id = ? AND group_id = ? AND status = 'CONFIRMED'
	`, nowStr, id, groupID)
	return err
}

// GetChatMemory returns recent conversation history and active group selection for (chatID, userID).
// Conversations older than 30 minutes automatically reset their messages while keeping activeGroupId.
func (r *MCPRepository) GetChatMemory(ctx context.Context, chatID, userID string) (*models.TelegramChatMemory, error) {
	var activeGroupID sql.NullString
	var messagesJSON, updatedAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT active_group_id, messages_json, updated_at
		FROM telegram_chat_memory
		WHERE chat_id = ? AND user_id = ?
	`, chatID, userID).Scan(&activeGroupID, &messagesJSON, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &models.TelegramChatMemory{
				ChatID:   chatID,
				UserID:   userID,
				Messages: []models.TelegramChatMessage{},
			}, nil
		}
		return nil, fmt.Errorf("failed to query chat memory: %w", err)
	}

	mem := &models.TelegramChatMemory{
		ChatID:    chatID,
		UserID:    userID,
		Messages:  []models.TelegramChatMessage{},
		UpdatedAt: updatedAt,
	}
	if activeGroupID.Valid && activeGroupID.String != "" {
		v := activeGroupID.String
		mem.ActiveGroupID = &v
	}

	if parsedTime, pErr := time.Parse(time.RFC3339, updatedAt); pErr == nil {
		if time.Since(parsedTime) <= 30*time.Minute && messagesJSON != "" {
			_ = json.Unmarshal([]byte(messagesJSON), &mem.Messages)
		}
	}
	if mem.Messages == nil {
		mem.Messages = []models.TelegramChatMessage{}
	}
	return mem, nil
}

// SaveChatMemory persists the last up to 10 messages for (chatID, userID), preserving activeGroupId when omitted.
func (r *MCPRepository) SaveChatMemory(ctx context.Context, chatID, userID string, activeGroupID *string, messages []models.TelegramChatMessage) error {
	if len(messages) > 10 {
		messages = messages[len(messages)-10:]
	}
	rawMsgs, err := json.Marshal(messages)
	if err != nil {
		return fmt.Errorf("failed to marshal chat memory: %w", err)
	}
	nowStr := time.Now().UTC().Format(time.RFC3339)

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO telegram_chat_memory (chat_id, user_id, active_group_id, messages_json, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(chat_id, user_id) DO UPDATE SET
			active_group_id = COALESCE(excluded.active_group_id, telegram_chat_memory.active_group_id),
			messages_json = excluded.messages_json,
			updated_at = excluded.updated_at
	`, chatID, userID, activeGroupID, string(rawMsgs), nowStr)
	if err != nil {
		return fmt.Errorf("failed to save chat memory: %w", err)
	}
	return nil
}

// SetActiveGroupForChat updates the active_group_id for a Telegram chat/user pair.
func (r *MCPRepository) SetActiveGroupForChat(ctx context.Context, chatID, userID, groupID string) error {
	nowStr := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO telegram_chat_memory (chat_id, user_id, active_group_id, messages_json, updated_at)
		VALUES (?, ?, ?, '[]', ?)
		ON CONFLICT(chat_id, user_id) DO UPDATE SET
			active_group_id = excluded.active_group_id,
			updated_at = excluded.updated_at
	`, chatID, userID, groupID, nowStr)
	return err
}

// LinkedTelegramGroup describes a group that has a bound Telegram chat ID.
type LinkedTelegramGroup struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	TelegramChatID string `json:"telegramChatId"`
}

// ListLinkedTelegramGroups returns all groups configured with a Telegram chat ID.
func (r *MCPRepository) ListLinkedTelegramGroups(ctx context.Context) ([]LinkedTelegramGroup, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, telegram_chat_id
		FROM groups
		WHERE telegram_chat_id IS NOT NULL AND telegram_chat_id <> ''
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list linked telegram groups: %w", err)
	}
	defer rows.Close()

	groups := make([]LinkedTelegramGroup, 0)
	for rows.Next() {
		var g LinkedTelegramGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.TelegramChatID); err != nil {
			return nil, fmt.Errorf("failed to scan linked telegram group: %w", err)
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}
