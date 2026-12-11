package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"

	"github.com/go-chi/chi/v5"
)

// TelegramHandler handles Telegram bot and pairing HTTP requests.
type TelegramHandler struct {
	telegramRepo    *repository.TelegramRepository
	mcpRepo         *repository.MCPRepository
	payBillHook     func(ctx context.Context, req models.TelegramPayBillRequest) (*models.Transaction, error)
	dailyDigestHook func(ctx context.Context, refDate string, dryRun bool) (interface{}, error)
	botSecret       string
}

func NewTelegramHandler(telegramRepo *repository.TelegramRepository, botSecret string) *TelegramHandler {
	return &TelegramHandler{
		telegramRepo: telegramRepo,
		botSecret:    botSecret,
	}
}

// WithMCP attaches MCPRepository and an optional two-way-sync PayPendingBill hook.
func (h *TelegramHandler) WithMCP(
	mcpRepo *repository.MCPRepository,
	payBillHook func(ctx context.Context, req models.TelegramPayBillRequest) (*models.Transaction, error),
) *TelegramHandler {
	h.mcpRepo = mcpRepo
	h.payBillHook = payBillHook
	return h
}

// WithDailyDigestHook attaches the proactive daily digest cron runner.
func (h *TelegramHandler) WithDailyDigestHook(fn func(ctx context.Context, refDate string, dryRun bool) (interface{}, error)) *TelegramHandler {
	h.dailyDigestHook = fn
	return h
}

// validateBotSecret checks if the incoming request has the valid bot secret header.
func (h *TelegramHandler) validateBotSecret(r *http.Request) bool {
	if h.botSecret == "" {
		// If secret is not configured, permit in development/test
		return true
	}
	secret := r.Header.Get("X-Telegram-Bot-Secret")
	if secret == "" {
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			secret = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}
	return secret == h.botSecret
}

// GetStatus handles GET /api/me/telegram/status (JWT protected).
func (h *TelegramHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	groupID := middleware.GetGroupID(r.Context())
	if userID == "" || groupID == "" {
		writeError(w, http.StatusBadRequest, "user or group context missing")
		return
	}

	status, err := h.telegramRepo.GetStatus(r.Context(), userID, groupID)
	if err != nil {
		log.Printf("ERROR: GetTelegramStatus: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get telegram status")
		return
	}

	writeJSON(w, http.StatusOK, status)
}

// GenerateLinkCode handles POST /api/me/telegram/link-code (JWT protected).
func (h *TelegramHandler) GenerateLinkCode(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	groupID := middleware.GetGroupID(r.Context())
	if userID == "" || groupID == "" {
		writeError(w, http.StatusBadRequest, "user or group context missing")
		return
	}

	res, err := h.telegramRepo.GenerateLinkCode(r.Context(), userID, groupID)
	if err != nil {
		log.Printf("ERROR: GenerateTelegramLinkCode: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to generate link code")
		return
	}

	writeJSON(w, http.StatusCreated, res)
}

// VerifyLink handles POST /api/telegram/verify-link (Called by Bot/Worker).
func (h *TelegramHandler) VerifyLink(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}

	var req models.VerifyTelegramLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if req.Code == "" || req.TelegramUserID == "" {
		writeError(w, http.StatusBadRequest, "code and telegramUserId are required")
		return
	}

	res, err := h.telegramRepo.VerifyAndLink(r.Context(), req)
	if err != nil {
		log.Printf("WARN: VerifyTelegramLink: %v", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, res)
}

// GetPendingBills handles GET /api/telegram/pending-bills (Called by Bot/Worker).
func (h *TelegramHandler) GetPendingBills(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}

	telegramUserID := r.URL.Query().Get("telegram_user_id")
	telegramChatID := r.URL.Query().Get("telegram_chat_id")

	if telegramUserID == "" && telegramChatID == "" {
		writeError(w, http.StatusBadRequest, "telegram_user_id or telegram_chat_id is required")
		return
	}

	res, err := h.telegramRepo.GetPendingBills(r.Context(), telegramUserID, telegramChatID)
	if err != nil {
		log.Printf("WARN: GetTelegramPendingBills: %v", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, res)
}

// PayPendingBill handles POST /api/telegram/pay-bill (Called by Bot/Worker).
func (h *TelegramHandler) PayPendingBill(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}

	var req models.TelegramPayBillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if req.TransactionID == "" {
		writeError(w, http.StatusBadRequest, "transactionId is required")
		return
	}

	var tx *models.Transaction
	var err error
	if h.payBillHook != nil && req.TelegramUserID != "" {
		tx, err = h.payBillHook(r.Context(), req)
	} else {
		tx, err = h.telegramRepo.PayPendingBill(r.Context(), req)
	}
	if err != nil {
		log.Printf("ERROR: PayPendingBill: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to pay bill: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tx)
}

// CreateTransaction handles POST /api/telegram/transactions (Called by Bot/Worker).
func (h *TelegramHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}

	var req models.TelegramCreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if req.TelegramUserID == "" {
		writeError(w, http.StatusBadRequest, "telegramUserId is required")
		return
	}
	if req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "amount must be greater than zero")
		return
	}

	if h.mcpRepo != nil {
		actor, err := h.mcpRepo.ResolveTelegramActor(r.Context(), req.TelegramUserID, req.TelegramChatID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if actor.GroupRole == models.RoleViewer {
			writeError(w, http.StatusForbidden, "insufficient group permissions (EDITOR required)")
			return
		}
	}

	tx, err := h.telegramRepo.CreateTransactionFromTelegram(r.Context(), req)
	if err != nil {
		log.Printf("ERROR: CreateTransactionFromTelegram: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create transaction: "+err.Error())
		return
	}

	if h.mcpRepo != nil && strings.TrimSpace(req.SlipRefNo) != "" && tx != nil && tx.GroupID != nil {
		_ = h.mcpRepo.RecordSlipReference(r.Context(), *tx.GroupID, req.SlipRefNo, tx.ID, tx.Amount)
	}

	writeJSON(w, http.StatusCreated, tx)
}

// GetUsage handles GET /api/telegram/usage and GET /api/me/telegram/usage.
func (h *TelegramHandler) GetUsage(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Telegram-Bot-Secret") != "" || h.botSecret != "" {
		if !h.validateBotSecret(r) && middleware.GetUserID(r.Context()) == "" {
			writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
			return
		}
	}

	stats, err := h.telegramRepo.GetUsageStats(r.Context())
	if err != nil {
		log.Printf("ERROR: GetTelegramUsage: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get usage stats: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

// IncrementUsage handles POST /api/telegram/usage/increment (Called by Worker).
func (h *TelegramHandler) IncrementUsage(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}

	var req models.IncrementUsageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	if err := h.telegramRepo.IncrementUsage(r.Context(), req); err != nil {
		log.Printf("ERROR: IncrementUsage: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to increment usage: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "usage incremented"})
}

// GetChatMemory handles GET /api/telegram/chat-memory (Called by Worker).
func (h *TelegramHandler) GetChatMemory(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}
	if h.mcpRepo == nil {
		writeError(w, http.StatusServiceUnavailable, "mcp repository not configured")
		return
	}

	tgUserID := r.URL.Query().Get("telegram_user_id")
	tgChatID := r.URL.Query().Get("telegram_chat_id")
	if tgUserID == "" || tgChatID == "" {
		writeError(w, http.StatusBadRequest, "telegram_user_id and telegram_chat_id are required")
		return
	}

	actor, err := h.mcpRepo.ResolveTelegramActor(r.Context(), tgUserID, tgChatID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	mem, err := h.mcpRepo.GetChatMemory(r.Context(), tgChatID, actor.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load chat memory")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"memory":          mem,
		"activeGroupId":   actor.GroupID,
		"activeGroupName": actor.GroupName,
		"groupRole":       actor.GroupRole,
	})
}

// SaveChatMemory handles PUT /api/telegram/chat-memory (Called by Worker).
func (h *TelegramHandler) SaveChatMemory(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) {
		writeError(w, http.StatusUnauthorized, "invalid or missing bot secret")
		return
	}
	if h.mcpRepo == nil {
		writeError(w, http.StatusServiceUnavailable, "mcp repository not configured")
		return
	}

	var req struct {
		TelegramUserID string                       `json:"telegramUserId"`
		TelegramChatID string                       `json:"telegramChatId"`
		ActiveGroupID  *string                      `json:"activeGroupId,omitempty"`
		Messages       []models.TelegramChatMessage `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}
	if req.TelegramUserID == "" || req.TelegramChatID == "" {
		writeError(w, http.StatusBadRequest, "telegramUserId and telegramChatId are required")
		return
	}

	actor, err := h.mcpRepo.ResolveTelegramActor(r.Context(), req.TelegramUserID, req.TelegramChatID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.mcpRepo.SaveChatMemory(r.Context(), req.TelegramChatID, actor.UserID, req.ActiveGroupID, req.Messages); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save chat memory")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "chat memory saved"})
}

// ListMCPTokens handles GET /api/me/mcp-tokens (JWT protected).
func (h *TelegramHandler) ListMCPTokens(w http.ResponseWriter, r *http.Request) {
	if h.mcpRepo == nil {
		writeError(w, http.StatusServiceUnavailable, "mcp repository not configured")
		return
	}
	userID := middleware.GetUserID(r.Context())
	groupID := middleware.GetGroupID(r.Context())
	if userID == "" || groupID == "" {
		writeError(w, http.StatusBadRequest, "user or group context missing")
		return
	}

	tokens, err := h.mcpRepo.ListPATs(r.Context(), userID, groupID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list mcp tokens")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"tokens": tokens})
}

// CreateMCPToken handles POST /api/me/mcp-tokens (JWT protected).
func (h *TelegramHandler) CreateMCPToken(w http.ResponseWriter, r *http.Request) {
	if h.mcpRepo == nil {
		writeError(w, http.StatusServiceUnavailable, "mcp repository not configured")
		return
	}
	userID := middleware.GetUserID(r.Context())
	groupID := middleware.GetGroupID(r.Context())
	if userID == "" || groupID == "" {
		writeError(w, http.StatusBadRequest, "user or group context missing")
		return
	}

	var req models.CreateMCPTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return
	}

	res, err := h.mcpRepo.CreatePAT(r.Context(), userID, groupID, req.Name, req.Scopes)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create mcp token")
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// RevokeMCPToken handles DELETE /api/me/mcp-tokens/{id} (JWT protected).
func (h *TelegramHandler) RevokeMCPToken(w http.ResponseWriter, r *http.Request) {
	if h.mcpRepo == nil {
		writeError(w, http.StatusServiceUnavailable, "mcp repository not configured")
		return
	}
	userID := middleware.GetUserID(r.Context())
	groupID := middleware.GetGroupID(r.Context())
	tokenID := chi.URLParam(r, "id")
	if userID == "" || groupID == "" || tokenID == "" {
		writeError(w, http.StatusBadRequest, "token id, user, and group are required")
		return
	}

	if err := h.mcpRepo.RevokePAT(r.Context(), tokenID, userID, groupID); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "mcp token revoked"})
}

// CronDailyDigest handles GET/POST /api/telegram/cron/daily-digest (Bot-secret protected).
func (h *TelegramHandler) CronDailyDigest(w http.ResponseWriter, r *http.Request) {
	if !h.validateBotSecret(r) && middleware.GetUserID(r.Context()) == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized: valid bot secret required")
		return
	}
	if h.dailyDigestHook == nil {
		writeError(w, http.StatusServiceUnavailable, "daily digest service not configured")
		return
	}

	dryRun := r.URL.Query().Get("dry_run") == "true"
	refDate := strings.TrimSpace(r.URL.Query().Get("date"))

	res, err := h.dailyDigestHook(r.Context(), refDate, dryRun)
	if err != nil {
		log.Printf("ERROR: CronDailyDigest: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to run daily digest: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
