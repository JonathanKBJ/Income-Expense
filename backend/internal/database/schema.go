package database

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// currentSchemaVersion must be incremented whenever adding a table, column,
// index, backfill, or default seed inside Migrate().
const currentSchemaVersion = 1

const createSchemaMetaTable = `
CREATE TABLE IF NOT EXISTS schema_meta (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    version    INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);
`

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id            TEXT PRIMARY KEY,
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('ADMIN', 'USER')),
    status        TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'INACTIVE')),
    telegram_user_id  TEXT,
    telegram_username TEXT,
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);
`

const createGroupsTable = `
CREATE TABLE IF NOT EXISTS groups (
    id               TEXT PRIMARY KEY,
    name             TEXT NOT NULL,
    telegram_chat_id TEXT,
    created_at       TEXT NOT NULL
);
`

const createGroupMembersTable = `
CREATE TABLE IF NOT EXISTS group_members (
    group_id TEXT NOT NULL,
    user_id  TEXT NOT NULL,
    PRIMARY KEY (group_id, user_id),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
const createGroupSettingsTable = `
CREATE TABLE IF NOT EXISTS group_settings (
    group_id     TEXT PRIMARY KEY,
    share_credit     INTEGER NOT NULL DEFAULT 1,
    share_loans      INTEGER NOT NULL DEFAULT 1,
    share_annual     INTEGER NOT NULL DEFAULT 1,
    cycle_cutoff_day INTEGER NOT NULL DEFAULT 1 CHECK (cycle_cutoff_day >= 1 AND cycle_cutoff_day <= 31),
    updated_at       TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);
`

// createTransactionsTable is the DDL for the transactions table.
const createTransactionsTable = `
CREATE TABLE IF NOT EXISTS transactions (
    id          TEXT PRIMARY KEY,
    type        TEXT NOT NULL CHECK (type IN ('INCOME', 'EXPENSE')),
    category    TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    amount      REAL NOT NULL CHECK (amount > 0),
    date        TEXT NOT NULL,
    status      TEXT CHECK (status IN ('PENDING', 'PAID') OR status IS NULL),
    paid_amount REAL CHECK (paid_amount >= 0 OR paid_amount IS NULL),
    group_id      TEXT,
    user_id       TEXT,
    created_by    TEXT,
    receipt_image TEXT,
    billing_cycle TEXT,
    credit_account_id TEXT,
    loan_id           TEXT,
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);
`

// createCategoriesTable is the DDL for the categories table.
const createCategoriesTable = `
CREATE TABLE IF NOT EXISTS categories (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('INCOME', 'EXPENSE')),
    group_id   TEXT,
    user_id    TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(name, type, group_id, user_id)
);
`

// createIndexes defines performance indexes for common query patterns.
const createIndexes = `
CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(date);
CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(type);
CREATE INDEX IF NOT EXISTS idx_transactions_group ON transactions(group_id);
CREATE INDEX IF NOT EXISTS idx_transactions_group_date ON transactions(group_id, date);
CREATE INDEX IF NOT EXISTS idx_categories_group ON categories(group_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_global_unique ON categories(name, type) WHERE group_id IS NULL AND user_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_group_cycle ON transactions(group_id, billing_cycle);
`

// createActivityLogTable is the DDL for the activity_log table (Phase 1: Group Awareness).
const createActivityLogTable = `
CREATE TABLE IF NOT EXISTS activity_log (
    id         TEXT PRIMARY KEY,
    group_id   TEXT NOT NULL,
    user_id    TEXT NOT NULL,
    action     TEXT NOT NULL CHECK (action IN (
        'CREATE_TRANSACTION', 'UPDATE_TRANSACTION', 'DELETE_TRANSACTION',
        'CREATE_CATEGORY', 'UPDATE_CATEGORY', 'DELETE_CATEGORY',
        'MEMBER_JOINED', 'MEMBER_LEFT', 'GROUP_CREATED'
    )),
    entity_type TEXT NOT NULL,
    entity_id   TEXT,
    details     TEXT,
    created_at  TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

const createActivityLogIndex = `
CREATE INDEX IF NOT EXISTS idx_activity_log_group ON activity_log(group_id, created_at);
`

// createGroupInvitesTable is the DDL for the group_invites table (Phase 2: Self-Service).
const createGroupInvitesTable = `
CREATE TABLE IF NOT EXISTS group_invites (
    id         TEXT PRIMARY KEY,
    group_id   TEXT NOT NULL,
    created_by TEXT NOT NULL,
    code       TEXT UNIQUE NOT NULL,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
);
`

const createGroupInvitesIndex = `
CREATE INDEX IF NOT EXISTS idx_group_invites_code ON group_invites(code);
`

// createTelegramLinkCodesTable is the DDL for one-time Telegram pairing codes.
const createTelegramLinkCodesTable = `
CREATE TABLE IF NOT EXISTS telegram_link_codes (
    code        TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,
    group_id    TEXT NOT NULL,
    expires_at  TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);
`

const createTelegramLinkCodesIndex = `
CREATE INDEX IF NOT EXISTS idx_telegram_link_codes_user ON telegram_link_codes(user_id);
`

const createTelegramIndexes = `
CREATE INDEX IF NOT EXISTS idx_users_telegram_user_id ON users(telegram_user_id);
CREATE INDEX IF NOT EXISTS idx_groups_telegram_chat_id ON groups(telegram_chat_id);
`

// createDailyUsageStatsTable is the DDL for tracking daily API and worker usage.
const createDailyUsageStatsTable = `
CREATE TABLE IF NOT EXISTS daily_usage_stats (
    date             TEXT PRIMARY KEY,
    gemini_calls     INTEGER NOT NULL DEFAULT 0,
    worker_requests  INTEGER NOT NULL DEFAULT 0,
    bot_transactions INTEGER NOT NULL DEFAULT 0,
    updated_at       TEXT NOT NULL
);
`

// createLoansTable is the DDL for the loans (debt tracking) table.
const createLoansTable = `
CREATE TABLE IF NOT EXISTS loans (
    id                TEXT PRIMARY KEY,
    type              TEXT NOT NULL CHECK (type IN ('BORROW', 'LEND')),
    name              TEXT NOT NULL,
    counterparty      TEXT NOT NULL,
    principal         REAL NOT NULL CHECK (principal > 0),
    term_months       INTEGER,
    installment_amount REAL,
    payment_day       INTEGER CHECK (payment_day IS NULL OR (payment_day >= 1 AND payment_day <= 31)),
    interest_rate     REAL,
    start_date        TEXT NOT NULL,
    end_date          TEXT,
    status            TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'CLOSED')),
    notes             TEXT DEFAULT '',
    group_id          TEXT NOT NULL,
    user_id           TEXT NOT NULL,
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

const createLoansIndex = `
CREATE INDEX IF NOT EXISTS idx_loans_group ON loans(group_id);
CREATE INDEX IF NOT EXISTS idx_loans_user ON loans(user_id);
`

const createLoanEntriesTable = `
CREATE TABLE IF NOT EXISTS loan_entries (
    id             TEXT PRIMARY KEY,
    loan_id        TEXT NOT NULL,
    entry_type     TEXT NOT NULL CHECK (entry_type IN ('WITHDRAWAL', 'DEPOSIT', 'INSTALLMENT')),
    amount         REAL NOT NULL CHECK (amount > 0),
    date           TEXT NOT NULL,
    description    TEXT DEFAULT '',
    receipt_image  TEXT,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    FOREIGN KEY (loan_id) REFERENCES loans(id) ON DELETE CASCADE
);
`

const createLoanEntriesIndex = `
CREATE INDEX IF NOT EXISTS idx_loan_entries_loan ON loan_entries(loan_id, date);
`

// createCreditAccountsTable is the DDL for credit cards, cash cards, and personal loans.
const createCreditAccountsTable = `
CREATE TABLE IF NOT EXISTS credit_accounts (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    type              TEXT NOT NULL CHECK (type IN ('CREDIT_CARD', 'CASH_CARD', 'PERSONAL_LOAN')),
    bank              TEXT NOT NULL DEFAULT '',
    credit_limit      REAL NOT NULL DEFAULT 0 CHECK (credit_limit >= 0),
    current_balance   REAL NOT NULL DEFAULT 0 CHECK (current_balance >= 0),
    balance_mode TEXT NOT NULL DEFAULT 'LEGACY',
    interest_balance REAL NOT NULL DEFAULT 0,
    fee_balance REAL NOT NULL DEFAULT 0,
    credit_limit_basis TEXT NOT NULL DEFAULT 'PRINCIPAL',
    allocation_order TEXT NOT NULL DEFAULT 'FEES_INTEREST_PRINCIPAL',
    balance_as_of_date TEXT,
    balance_note TEXT NOT NULL DEFAULT '',
    statement_day     INTEGER CHECK (statement_day IS NULL OR (statement_day >= 1 AND statement_day <= 31)),
    payment_due_day   INTEGER CHECK (payment_due_day IS NULL OR (payment_due_day >= 1 AND payment_due_day <= 31)),
    statement_date    TEXT,
    statement_balance REAL,
    statement_minimum_due REAL,
    statement_due_date TEXT,
    interest_rate     REAL DEFAULT 0,
    min_payment_rate  REAL DEFAULT 5.0,
    min_payment_floor REAL DEFAULT 500.0,
    min_payment_calc_mode TEXT NOT NULL DEFAULT 'BALANCE_PERCENT' CHECK (min_payment_calc_mode IN ('BALANCE_PERCENT', 'PRINCIPAL_PERCENT_PLUS_INTEREST', 'INTEREST_ONLY')),
    status            TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'CLOSED')),
    notes             TEXT DEFAULT '',
    group_id          TEXT NOT NULL,
    user_id           TEXT NOT NULL,
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

const createCreditAccountsIndex = `
CREATE INDEX IF NOT EXISTS idx_credit_accounts_group ON credit_accounts(group_id);
CREATE INDEX IF NOT EXISTS idx_credit_accounts_user ON credit_accounts(user_id);
`

// createCreditInstallmentsTable is the DDL for fixed installment plans (e.g. 0% 10 months, loan terms).
const createCreditInstallmentsTable = `
CREATE TABLE IF NOT EXISTS credit_installments (
    id             TEXT PRIMARY KEY,
    account_id     TEXT NOT NULL,
    item_name      TEXT NOT NULL,
    total_amount   REAL NOT NULL CHECK (total_amount > 0),
    monthly_amount REAL NOT NULL CHECK (monthly_amount > 0),
    total_terms    INTEGER NOT NULL CHECK (total_terms > 0),
    paid_terms     INTEGER NOT NULL DEFAULT 0 CHECK (paid_terms >= 0),
    interest_rate  REAL DEFAULT 0,
    interest_type  TEXT NOT NULL DEFAULT 'FLAT' CHECK (interest_type IN ('FLAT', 'EFFECTIVE')),
    remaining_balance REAL DEFAULT 0,
    start_date     TEXT NOT NULL,
    end_date       TEXT,
    status         TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'COMPLETED')),
    notes          TEXT DEFAULT '',
    early_settlement_date TEXT,
    early_settlement_note TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    FOREIGN KEY (account_id) REFERENCES credit_accounts(id) ON DELETE CASCADE
);
`

const createCreditInstallmentsIndex = `
CREATE INDEX IF NOT EXISTS idx_credit_installments_account ON credit_installments(account_id);
`

// createCreditTransactionsTable records charges/withdrawals and bill payments.
const createCreditTransactionsTable = `
CREATE TABLE IF NOT EXISTS credit_transactions (
    id             TEXT PRIMARY KEY,
    account_id     TEXT NOT NULL,
    type           TEXT NOT NULL CHECK (type IN ('CHARGE', 'PAYMENT')),
    amount         REAL NOT NULL CHECK (amount > 0),
    date           TEXT NOT NULL,
    description    TEXT DEFAULT '',
    payment_type   TEXT CHECK (payment_type IS NULL OR payment_type IN ('FULL', 'MINIMUM', 'CUSTOM', 'INSTALLMENT')),
    installment_id TEXT,
    receipt_image  TEXT,
    principal_amount REAL,
    interest_amount REAL,
    fee_amount REAL,
    allocation_source TEXT,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL,
    FOREIGN KEY (account_id) REFERENCES credit_accounts(id) ON DELETE CASCADE,
    FOREIGN KEY (installment_id) REFERENCES credit_installments(id) ON DELETE SET NULL
);
`

const createCreditTransactionsIndex = `
CREATE INDEX IF NOT EXISTS idx_credit_transactions_account ON credit_transactions(account_id, date);
`

const createCreditReconciliationsTable = `
CREATE TABLE IF NOT EXISTS credit_balance_reconciliations (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL,
    group_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    as_of_date TEXT NOT NULL,
    principal_balance REAL NOT NULL,
    interest_balance REAL NOT NULL,
    fee_balance REAL NOT NULL,
    credit_limit_basis TEXT NOT NULL,
    allocation_order TEXT NOT NULL,
    note TEXT NOT NULL,
    prior_balance REAL NOT NULL,
    prior_mode TEXT NOT NULL,
    historical_allocations TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_credit_reconciliations_account ON credit_balance_reconciliations(account_id, created_at);
CREATE TRIGGER IF NOT EXISTS credit_reconciliations_no_update
BEFORE UPDATE ON credit_balance_reconciliations BEGIN SELECT RAISE(ABORT, 'credit reconciliation audit is immutable'); END;
CREATE TRIGGER IF NOT EXISTS credit_reconciliations_no_delete
BEFORE DELETE ON credit_balance_reconciliations BEGIN SELECT RAISE(ABORT, 'credit reconciliation audit is immutable'); END;
`

const createPayeeAliasesTable = `
CREATE TABLE IF NOT EXISTS payee_aliases (
    id                 TEXT PRIMARY KEY,
    group_id           TEXT NOT NULL,
    normalized_payee   TEXT NOT NULL,
    raw_payee          TEXT NOT NULL,
    bank_name          TEXT NOT NULL DEFAULT '',
    target_description TEXT NOT NULL,
    target_category    TEXT NOT NULL DEFAULT '',
    credit_account_id  TEXT,
    loan_id            TEXT,
    hit_count          INTEGER NOT NULL DEFAULT 1,
    last_used_at       TEXT NOT NULL,
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL,
    UNIQUE(group_id, normalized_payee),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);
`

const createPayeeAliasesIndex = `
CREATE INDEX IF NOT EXISTS idx_payee_aliases_group ON payee_aliases(group_id, normalized_payee);
`

const createSlipReferencesTable = `
CREATE TABLE IF NOT EXISTS slip_references (
    id             TEXT PRIMARY KEY,
    group_id       TEXT NOT NULL,
    ref_key        TEXT NOT NULL,
    transaction_id TEXT NOT NULL,
    amount         REAL NOT NULL,
    created_at     TEXT NOT NULL,
    UNIQUE(group_id, ref_key),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);
`

const createSlipReferencesIndex = `
CREATE INDEX IF NOT EXISTS idx_slip_references_group ON slip_references(group_id, ref_key);
`

const createMCPPendingActionsTable = `
CREATE TABLE IF NOT EXISTS mcp_pending_actions (
    id           TEXT PRIMARY KEY,
    group_id     TEXT NOT NULL,
    user_id      TEXT NOT NULL,
    chat_id      TEXT NOT NULL DEFAULT '',
    tool_name    TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    preview_text TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'CONFIRMED', 'CANCELLED', 'EXPIRED')),
    expires_at   TEXT NOT NULL,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

const createMCPPendingActionsIndex = `
CREATE INDEX IF NOT EXISTS idx_mcp_pending_actions_lookup ON mcp_pending_actions(id, group_id, status);
`

const createTelegramChatMemoryTable = `
CREATE TABLE IF NOT EXISTS telegram_chat_memory (
    chat_id         TEXT NOT NULL,
    user_id         TEXT NOT NULL,
    active_group_id TEXT,
    messages_json   TEXT NOT NULL DEFAULT '[]',
    updated_at      TEXT NOT NULL,
    PRIMARY KEY (chat_id, user_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

const createMCPAPITokensTable = `
CREATE TABLE IF NOT EXISTS mcp_api_tokens (
    id           TEXT PRIMARY KEY,
    user_id      TEXT NOT NULL,
    group_id     TEXT NOT NULL,
    name         TEXT NOT NULL,
    token_hash   TEXT UNIQUE NOT NULL,
    scopes       TEXT NOT NULL DEFAULT 'read,write',
    last_used_at TEXT,
    revoked_at   TEXT,
    created_at   TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
);
`

const createMCPAPITokensIndex = `
CREATE INDEX IF NOT EXISTS idx_mcp_api_tokens_user ON mcp_api_tokens(user_id, group_id);
`

// defaultCategories are seeded on first migration using INSERT OR IGNORE.
var defaultCategories = map[string][]string{
	"INCOME": {
		"Salary",
		"Freelance",
		"Investment",
		"Rental",
		"Gift",
		"Refund",
		"Other",
	},
	"EXPENSE": {
		"Food & Dining",
		"Transportation",
		"Housing",
		"Utilities",
		"Healthcare",
		"Entertainment",
		"Shopping",
		"Education",
		"Insurance",
		"Savings",
		"Other",
	},
}

// Migrate runs the database schema migration.
func (d *DB) Migrate() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Fast path: skip ~85-90 DDL/ALTER/seed round-trips when schema version is already current.
	var existingVersion int
	if err := d.QueryRowContext(ctx, `SELECT version FROM schema_meta WHERE id = 1`).Scan(&existingVersion); err == nil && existingVersion >= currentSchemaVersion {
		return nil
	}

	// Create new tables
	tables := []struct {
		name string
		ddl  string
	}{
		{"users", createUsersTable},
		{"groups", createGroupsTable},
		{"group_members", createGroupMembersTable},
		{"transactions", createTransactionsTable},
		{"categories", createCategoriesTable},
		{"activity_log", createActivityLogTable},
		{"group_invites", createGroupInvitesTable},
		{"loans", createLoansTable},
		{"loan_entries", createLoanEntriesTable},
		{"credit_accounts", createCreditAccountsTable},
		{"credit_installments", createCreditInstallmentsTable},
		{"credit_transactions", createCreditTransactionsTable},
		{"credit_balance_reconciliations", createCreditReconciliationsTable},
		{"group_settings", createGroupSettingsTable},
		{"telegram_link_codes", createTelegramLinkCodesTable},
		{"daily_usage_stats", createDailyUsageStatsTable},
		{"payee_aliases", createPayeeAliasesTable},
		{"slip_references", createSlipReferencesTable},
		{"mcp_pending_actions", createMCPPendingActionsTable},
		{"telegram_chat_memory", createTelegramChatMemoryTable},
		{"mcp_api_tokens", createMCPAPITokensTable},
	}

	for _, t := range tables {
		if _, err := d.ExecContext(ctx, t.ddl); err != nil {
			return fmt.Errorf("failed to create %s table: %w", t.name, err)
		}
	}

	// Add columns to existing tables if they don't exist (handle evolution)
	// SQLite ALTER TABLE ADD COLUMN is limited but works for simple additions.
	alterations := []string{
		"ALTER TABLE transactions ADD COLUMN group_id TEXT",
		"ALTER TABLE transactions ADD COLUMN user_id TEXT",
		"ALTER TABLE transactions ADD COLUMN receipt_image TEXT",
		"ALTER TABLE transactions ADD COLUMN created_by TEXT",
		"ALTER TABLE categories ADD COLUMN group_id TEXT",
		"ALTER TABLE users ADD COLUMN telegram_user_id TEXT",
		"ALTER TABLE users ADD COLUMN telegram_username TEXT",
		"ALTER TABLE groups ADD COLUMN telegram_chat_id TEXT",
		"ALTER TABLE transactions ADD COLUMN billing_cycle TEXT",
		"ALTER TABLE group_settings ADD COLUMN cycle_cutoff_day INTEGER NOT NULL DEFAULT 1",
		"ALTER TABLE transactions ADD COLUMN credit_account_id TEXT",
		"ALTER TABLE transactions ADD COLUMN loan_id TEXT",
	}
	for _, sql := range alterations {
		// We ignore errors because the columns might already exist
		_, _ = d.ExecContext(ctx, sql)
	}
	if err := d.migrateCreditAllocations(ctx); err != nil {
		return err
	}
	// Migration for categories to update UNIQUE constraint and add user_id
	var hasUserID int
	_ = d.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('categories') WHERE name='user_id'").Scan(&hasUserID)
	if hasUserID == 0 {
		// Table exists but lacks user_id, or it's a fresh install where CREATE TABLE above already run
		// However, if CREATE TABLE IF NOT EXISTS already ran, hasUserID would be 1.
		// If it's an old table, we need to migrate.
		// Check if the table actually exists first (pragma_table_info returns nothing if table doesn't exist)
		var tableExists int
		_ = d.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name='categories'").Scan(&tableExists)

		if tableExists > 0 {
			// Perform migration: rename, create new, copy, drop
			migrationSQL := []string{
				"ALTER TABLE categories RENAME TO categories_old",
				createCategoriesTable,
				"INSERT INTO categories (id, name, type, group_id, created_at, updated_at) SELECT id, name, type, group_id, created_at, updated_at FROM categories_old",
				"DROP TABLE categories_old",
			}
			for _, sql := range migrationSQL {
				if _, err := d.ExecContext(ctx, sql); err != nil {
					return fmt.Errorf("failed to migrate categories table: %w", err)
				}
			}
		}
	}

	// Create/Recreate UNIQUE constraint on categories for group_id
	// Note: SQLite doesn't support ALTER TABLE DROP CONSTRAINT or ADD CONSTRAINT.
	// We'll rely on the CREATE TABLE IF NOT EXISTS for new setups.
	// For existing ones, we might need a more complex migration if we want to enforce it.
	// For now, let's keep it simple.

	// Migration for group_members to add role column (Phase 1: Group Awareness)
	var hasRole int
	_ = d.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('group_members') WHERE name='role'").Scan(&hasRole)
	if hasRole == 0 {
		// Add role column with default 'MEMBER'
		_, _ = d.ExecContext(ctx, `ALTER TABLE group_members ADD COLUMN role TEXT NOT NULL DEFAULT 'EDITOR' CHECK (role IN ('OWNER', 'EDITOR', 'VIEWER'))`)
		// Promote the first member of each group to OWNER
		_, _ = d.ExecContext(ctx, `
			UPDATE group_members SET role = 'OWNER'
			WHERE rowid IN (
				SELECT MIN(rowid) FROM group_members GROUP BY group_id
			)
		`)
	}

	// Create indexes
	if _, err := d.ExecContext(ctx, createIndexes); err != nil {
		// If index creation fails due to existing duplicates, we handle that by cleaning up duplicates first
		// This can happen if the database already has many duplicates before this index was added.
	}

	// Clean up any duplicate global categories before proceeding
	cleanupSQL := `
		DELETE FROM categories 
		WHERE id NOT IN (
			SELECT MIN(id) 
			FROM categories 
			WHERE group_id IS NULL AND user_id IS NULL 
			GROUP BY name, type
		) AND group_id IS NULL AND user_id IS NULL;
	`
	_, _ = d.ExecContext(ctx, cleanupSQL)

	// Re-try create indexes (in case it failed above)
	if _, err := d.ExecContext(ctx, createIndexes); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	// Create new feature indexes (Phase 1: activity_log, Phase 2: group_invites)
	if _, err := d.ExecContext(ctx, createActivityLogIndex); err != nil {
		return fmt.Errorf("failed to create activity_log index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createGroupInvitesIndex); err != nil {
		return fmt.Errorf("failed to create group_invites index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createLoansIndex); err != nil {
		return fmt.Errorf("failed to create loans index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createLoanEntriesIndex); err != nil {
		return fmt.Errorf("failed to create loan_entries index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createCreditAccountsIndex); err != nil {
		return fmt.Errorf("failed to create credit_accounts index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createCreditInstallmentsIndex); err != nil {
		return fmt.Errorf("failed to create credit_installments index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createCreditTransactionsIndex); err != nil {
		return fmt.Errorf("failed to create credit_transactions index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createTelegramLinkCodesIndex); err != nil {
		return fmt.Errorf("failed to create telegram_link_codes index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createTelegramIndexes); err != nil {
		return fmt.Errorf("failed to create telegram indexes: %w", err)
	}
	if _, err := d.ExecContext(ctx, createPayeeAliasesIndex); err != nil {
		return fmt.Errorf("failed to create payee_aliases index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createSlipReferencesIndex); err != nil {
		return fmt.Errorf("failed to create slip_references index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createMCPPendingActionsIndex); err != nil {
		return fmt.Errorf("failed to create mcp_pending_actions index: %w", err)
	}
	if _, err := d.ExecContext(ctx, createMCPAPITokensIndex); err != nil {
		return fmt.Errorf("failed to create mcp_api_tokens index: %w", err)
	}

	// Alterations for credit_installments evolution
	creditInstAlterations := []string{
		"ALTER TABLE credit_installments ADD COLUMN interest_rate REAL DEFAULT 0",
		"ALTER TABLE credit_installments ADD COLUMN interest_type TEXT NOT NULL DEFAULT 'FLAT'",
		"ALTER TABLE credit_installments ADD COLUMN remaining_balance REAL DEFAULT 0",
		"ALTER TABLE credit_installments ADD COLUMN end_date TEXT",
	}
	for _, sql := range creditInstAlterations {
		_, _ = d.ExecContext(ctx, sql)
	}

	// Settlement metadata must be available before serving any credit queries.
	for _, column := range []struct{ name, kind string }{
		{"early_settlement_date", "TEXT"},
		{"early_settlement_note", "TEXT NOT NULL DEFAULT ''"},
	} {
		var exists int
		if err := d.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('credit_installments') WHERE name = ?", column.name).Scan(&exists); err != nil {
			return fmt.Errorf("failed to inspect installment column %s: %w", column.name, err)
		}
		if exists == 0 {
			if _, err := d.ExecContext(ctx, "ALTER TABLE credit_installments ADD COLUMN "+column.name+" "+column.kind); err != nil {
				return fmt.Errorf("failed to add installment column %s: %w", column.name, err)
			}
		}
	}

	// Alterations for credit_accounts calculation modes
	creditAccountAlterations := []string{
		"ALTER TABLE credit_accounts ADD COLUMN min_payment_calc_mode TEXT NOT NULL DEFAULT 'BALANCE_PERCENT'",
	}
	for _, sql := range creditAccountAlterations {
		_, _ = d.ExecContext(ctx, sql)
	}
	// Preserve existing accounts without a snapshot; fail rather than silently
	// continuing with a partially migrated account schema.
	for _, column := range []struct{ name, kind string }{
		{"statement_date", "TEXT"},
		{"statement_balance", "REAL"},
		{"statement_minimum_due", "REAL"},
		{"statement_due_date", "TEXT"},
	} {
		var exists int
		if err := d.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('credit_accounts') WHERE name = ?", column.name).Scan(&exists); err != nil {
			return fmt.Errorf("failed to inspect credit account column %s: %w", column.name, err)
		}
		if exists == 0 {
			if _, err := d.ExecContext(ctx, "ALTER TABLE credit_accounts ADD COLUMN "+column.name+" "+column.kind); err != nil {
				return fmt.Errorf("failed to add credit account column %s: %w", column.name, err)
			}
		}
	}
	// Fix orphaned transactions and categories by assigning them to their user's primary group
	migrationSQL := []string{
		`UPDATE transactions 
		 SET group_id = (SELECT group_id FROM group_members WHERE user_id = transactions.user_id LIMIT 1) 
		 WHERE (group_id IS NULL OR group_id = '') AND user_id IS NOT NULL`,

		`UPDATE categories 
		 SET group_id = (SELECT group_id FROM group_members WHERE user_id = categories.user_id LIMIT 1) 
		 WHERE (group_id IS NULL OR group_id = '') AND user_id IS NOT NULL`,
	}
	for _, sql := range migrationSQL {
		_, _ = d.ExecContext(ctx, sql)
	}

	// Backfill created_by for existing transactions (set to user_id where NULL)
	_, _ = d.ExecContext(ctx, `UPDATE transactions SET created_by = user_id WHERE created_by IS NULL AND user_id IS NOT NULL`)

	// Seed default categories for NULL group (global defaults or template)
	if err := d.seedCategories(ctx); err != nil {
		return fmt.Errorf("failed to seed default categories: %w", err)
	}

	// Record completed schema version so subsequent cold starts skip full migration.
	if _, err := d.ExecContext(ctx, createSchemaMetaTable); err != nil {
		return fmt.Errorf("failed to create schema_meta table: %w", err)
	}
	if _, err := d.ExecContext(ctx, `
		INSERT INTO schema_meta (id, version, updated_at)
		VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET version = excluded.version, updated_at = excluded.updated_at
	`, currentSchemaVersion, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return fmt.Errorf("failed to record schema version: %w", err)
	}

	return nil
}

// seedCategories inserts default categories if they don't already exist.
func (d *DB) seedCategories(ctx context.Context) error {
	now := time.Now().UTC().Format(time.RFC3339)

	for catType, names := range defaultCategories {
		for _, name := range names {
			id := uuid.New().String()
			_, err := d.ExecContext(ctx,
				`INSERT OR IGNORE INTO categories (id, name, type, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
				id, name, catType, now, now,
			)
			if err != nil {
				return fmt.Errorf("failed to seed category %q (%s): %w", name, catType, err)
			}
		}
	}

	return nil
}
