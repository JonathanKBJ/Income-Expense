package router

import (
	"net/http"

	"expense-tracker/internal/handlers"
	"expense-tracker/internal/middleware"
	"expense-tracker/internal/models"
	"expense-tracker/internal/service"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// New creates and configures the HTTP router with all middleware and routes.
func New(
	authService *service.AuthService,
	authHandler *handlers.AuthHandler,
	adminHandler *handlers.AdminHandler,
	txHandler *handlers.TransactionHandler,
	catHandler *handlers.CategoryHandler,
	groupHandler *handlers.GroupHandler,
	loanHandler *handlers.LoanHandler,
	creditHandler *handlers.CreditHandler,
	telegramHandler *handlers.TelegramHandler,
	mcpHandler http.Handler,
) http.Handler {
	r := chi.NewRouter()

	// --- Global Middleware ---
	r.Use(chimiddleware.Logger)               // Log every request
	r.Use(chimiddleware.Recoverer)            // Recover from panics
	r.Use(chimiddleware.RequestID)            // Inject request ID
	r.Use(chimiddleware.RealIP)               // Get real client IP
	r.Use(chimiddleware.Heartbeat("/health")) // Health check endpoint

	// CORS configuration for React frontend
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"https://expensetracker-ashen-nu.vercel.app",
			"http://localhost:3000",
			"http://localhost:5173",
			"http://127.0.0.1:5173",
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", "Mcp-Protocol-Version", "X-Telegram-Bot-Secret", "X-Telegram-User-Id", "X-Telegram-Chat-Id"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// --- Embedded MCP Streamable HTTP Endpoint ---
	if mcpHandler != nil {
		r.Handle("/mcp", mcpHandler)
	}

	// --- Public Routes ---
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// --- Telegram Bot API Routes (Protected by X-Telegram-Bot-Secret) ---
	r.Route("/api/telegram", func(r chi.Router) {
		r.Post("/verify-link", telegramHandler.VerifyLink)
		r.Get("/pending-bills", telegramHandler.GetPendingBills)
		r.Post("/pay-bill", telegramHandler.PayPendingBill)
		r.Post("/transactions", telegramHandler.CreateTransaction)
		r.Get("/usage", telegramHandler.GetUsage)
		r.Post("/usage/increment", telegramHandler.IncrementUsage)
		r.Get("/chat-memory", telegramHandler.GetChatMemory)
		r.Put("/chat-memory", telegramHandler.SaveChatMemory)
		r.Post("/cron/daily-digest", telegramHandler.CronDailyDigest)
		r.Get("/cron/daily-digest", telegramHandler.CronDailyDigest)
		r.Post("/cron/post-installments", creditHandler.CronPostInstallments)
		r.Get("/cron/post-installments", creditHandler.CronPostInstallments)
	})

	// --- Protected API Routes ---
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(authService))

		r.Route("/api", func(r chi.Router) {
			// Transaction routes
			r.Route("/transactions", func(r chi.Router) {
				// Read: all group members
				r.Get("/", txHandler.GetTransactions)
				r.Get("/compact", txHandler.GetTransactionsCompact)
				r.Get("/annual", txHandler.GetAnnualSummary)
				r.Get("/wallet-summary", txHandler.GetWalletSummary)
				r.Get("/sync-credit-dues", txHandler.GetSyncDuesPreview)
				// Write: EDITOR+
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/", txHandler.CreateTransaction)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/batch", txHandler.CreateTransactionsBatch)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/batch", txHandler.BatchUpdate)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/clone", txHandler.CloneMonth)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/batch-to-group", txHandler.CreateTransactionsBatchToGroup)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/{id}", txHandler.UpdateTransaction)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}", txHandler.DeleteTransaction)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/batch", txHandler.DeleteTransactionsBatch)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/apply-sync-dues", txHandler.ApplySyncDues)
			})

			// Category routes
			r.Route("/categories", func(r chi.Router) {
				// Read: all group members
				r.Get("/", catHandler.GetCategories)
				// Write: EDITOR+
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/", catHandler.CreateCategory)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/{id}", catHandler.UpdateCategory)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}", catHandler.DeleteCategory)
			})

			// Group & Activity routes (authenticated, all users)
			r.Route("/me", func(r chi.Router) {
				r.Get("/group", groupHandler.GetMyGroup)
				r.Patch("/group", groupHandler.UpdateGroupName)
				r.Get("/group/settings", groupHandler.GetGroupSettings)
				r.Patch("/group/settings", groupHandler.UpdateGroupSettings)
				r.Get("/groups", groupHandler.ListMyGroups)
				r.Post("/groups", groupHandler.CreateMyGroup)
				r.Delete("/groups/{id}", groupHandler.DeleteMyGroup)
				r.Post("/switch-group", groupHandler.SwitchGroup)
				r.Get("/activity", groupHandler.GetActivityFeed)
				r.Post("/group/invite", groupHandler.CreateInvite)
				r.Post("/group/join", groupHandler.JoinGroup)
				r.Post("/group/leave", groupHandler.LeaveGroup)
				r.Route("/telegram", func(r chi.Router) {
					r.Get("/status", telegramHandler.GetStatus)
					r.Post("/link-code", telegramHandler.GenerateLinkCode)
					r.Get("/usage", telegramHandler.GetUsage)
				})
				r.Route("/mcp-tokens", func(r chi.Router) {
					r.Get("/", telegramHandler.ListMCPTokens)
					r.Post("/", telegramHandler.CreateMCPToken)
					r.Delete("/{id}", telegramHandler.RevokeMCPToken)
				})
			})

			// Loan routes (EDITOR+)
			r.Route("/loans", func(r chi.Router) {
				r.Get("/", loanHandler.ListLoans)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/", loanHandler.CreateLoan)
				r.Get("/{id}", loanHandler.GetLoanDetail)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/{id}", loanHandler.UpdateLoan)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}", loanHandler.DeleteLoan)
				r.Get("/{id}/entries", loanHandler.ListEntries)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/{id}/entries", loanHandler.AddEntry)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}/entries/{eid}", loanHandler.DeleteEntry)
			})

			// Credit Accounts & Loans routes (EDITOR+)
			r.Route("/credit-accounts", func(r chi.Router) {
				r.Get("/", creditHandler.ListAccounts)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/", creditHandler.CreateAccount)
				r.Get("/{id}", creditHandler.GetAccountDetail)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/{id}", creditHandler.UpdateAccount)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}", creditHandler.DeleteAccount)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/{id}/reconcile", creditHandler.ReconcileAccount)

				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/{id}/installments", creditHandler.AddInstallment)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Patch("/{id}/installments/{iid}", creditHandler.UpdateInstallment)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/{id}/installments/{iid}/settle-early", creditHandler.SettleInstallmentEarly)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}/installments/{iid}", creditHandler.DeleteInstallment)

				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Post("/{id}/transactions", creditHandler.AddTransaction)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Put("/{id}/transactions/{txId}", creditHandler.UpdateTransaction)
				r.With(middleware.GroupRoleMiddleware(models.RoleEditor)).Delete("/{id}/transactions/{tid}", creditHandler.DeleteTransaction)
				r.Post("/cron/post-installments", creditHandler.CronPostInstallments)
				r.Get("/cron/post-installments", creditHandler.CronPostInstallments)
			})

			// Admin routes (Protected by Auth + AdminOnly)
			r.Route("/admin", func(r chi.Router) {
				r.Use(middleware.AdminOnly)
				r.Get("/users", adminHandler.ListUsers)
				r.Patch("/users/{id}/status", adminHandler.UpdateUserStatus)
				r.Patch("/users/{id}/reset-password", adminHandler.ResetUserPassword)
				r.Get("/groups", adminHandler.ListGroups)
				r.Get("/groups/{id}/members", adminHandler.GetGroupMembers)
				r.Post("/groups/{id}/members", adminHandler.AddMemberToGroup)
				r.Delete("/groups/{id}/members/{userID}", adminHandler.RemoveMemberFromGroup)
			})
		})
	})

	return r
}
