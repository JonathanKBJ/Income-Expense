package mcp

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
	"expense-tracker/internal/service"
)

// Authenticator resolves an HTTP request into an ActorContext using either:
// 1. Trusted Telegram Worker headers (X-Telegram-Bot-Secret + X-Telegram-User-Id [+ X-Telegram-Chat-Id])
// 2. External MCP Personal Access Token (Authorization: Bearer ie_mcp_...)
// 3. Standard Web JWT (Authorization: Bearer <jwt>)
type Authenticator struct {
	mcpRepo     *repository.MCPRepository
	authService *service.AuthService
	botSecret   string
}

// NewAuthenticator creates an Authenticator for the embedded MCP server.
func NewAuthenticator(mcpRepo *repository.MCPRepository, authService *service.AuthService, botSecret string) *Authenticator {
	return &Authenticator{
		mcpRepo:     mcpRepo,
		authService: authService,
		botSecret:   botSecret,
	}
}

// Authenticate extracts and validates the caller identity and active group.
func (a *Authenticator) Authenticate(r *http.Request) (*models.ActorContext, error) {
	ctx := r.Context()

	// 1. Trusted Telegram Bot Worker bridge (fail-closed if botSecret is unset)
	tgSecret := r.Header.Get("X-Telegram-Bot-Secret")
	tgUserID := strings.TrimSpace(r.Header.Get("X-Telegram-User-Id"))
	if tgUserID != "" {
		if a.botSecret == "" {
			return nil, errors.New("telegram bot authentication is not configured")
		}
		if subtle.ConstantTimeCompare([]byte(tgSecret), []byte(a.botSecret)) != 1 {
			return nil, errors.New("invalid telegram bot secret")
		}
		tgChatID := strings.TrimSpace(r.Header.Get("X-Telegram-Chat-Id"))
		return a.mcpRepo.ResolveTelegramActor(ctx, tgUserID, tgChatID)
	}

	// 2. Bearer token: either MCP PAT (ie_mcp_...) or standard Web JWT
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if authHeader == "" {
		return nil, errors.New("missing authentication credentials")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, errors.New("invalid authorization header format")
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return nil, errors.New("empty bearer token")
	}

	if strings.HasPrefix(token, "ie_mcp_") {
		return a.mcpRepo.ResolvePATActor(ctx, token)
	}

	if a.authService == nil {
		return nil, errors.New("jwt authentication not configured")
	}

	claims, err := a.authService.ValidateToken(token)
	if err != nil {
		return nil, errors.New("invalid or expired token")
	}

	userID, _ := claims["sub"].(string)
	groupID, _ := claims["groupId"].(string)
	return a.mcpRepo.ResolveActorByIDs(ctx, userID, groupID)
}

var roleRank = map[models.GroupRole]int{
	models.RoleOwner:  3,
	models.RoleEditor: 2,
	models.RoleViewer: 1,
}

func hasMinGroupRole(actor *models.ActorContext, minRole models.GroupRole) bool {
	if actor == nil {
		return false
	}
	return roleRank[actor.GroupRole] >= roleRank[minRole]
}

func hasPATWriteScope(actor *models.ActorContext) bool {
	if actor == nil {
		return false
	}
	if actor.Source != "pat" {
		return true
	}
	for _, s := range strings.Split(strings.ToLower(actor.Scopes), ",") {
		trimmed := strings.TrimSpace(s)
		if trimmed == "write" || trimmed == "*" {
			return true
		}
	}
	return false
}
