package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"expense-tracker/internal/config"
	"expense-tracker/internal/database"
	"expense-tracker/internal/handlers"
	"expense-tracker/internal/mcp"
	"expense-tracker/internal/models"
	"expense-tracker/internal/repository"
	"expense-tracker/internal/router"
	"expense-tracker/internal/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Expense Tracker API server...")

	// Load configuration from environment variables
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("Configuration loaded (port=%s, db=%s)", cfg.ServerPort, cfg.TursoDatabaseURL)

	// Connect to Turso database
	db, err := database.New(cfg.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to Turso database")

	// Run schema migration
	migrateStart := time.Now()
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run database migration: %v", err)
	}
	log.Printf("Database migration completed in %s", time.Since(migrateStart).Round(time.Millisecond))

	// Initialize layers: Repository → Service → Handler → Router
	userRepo := repository.NewUserRepository(db.DB) // Access underlying *sql.DB
	groupRepo := repository.NewGroupRepository(db.DB)
	activityRepo := repository.NewActivityLogRepository(db.DB)
	inviteRepo := repository.NewGroupInviteRepository(db.DB)

	authService := service.NewAuthService(userRepo, groupRepo)

	authHandler := handlers.NewAuthHandler(authService)
	adminHandler := handlers.NewAdminHandler(userRepo, groupRepo, activityRepo, authService)

	telegramRepo := repository.NewTelegramRepository(db.DB)
	telegramHandler := handlers.NewTelegramHandler(telegramRepo, cfg.TelegramBotSecret)

	loanRepo := repository.NewLoanRepository(db.DB)
	loanHandler := handlers.NewLoanHandler(loanRepo, groupRepo)

	creditRepo := repository.NewCreditRepository(db.DB)
	creditHandler := handlers.NewCreditHandler(creditRepo, groupRepo).WithTelegram(telegramRepo, cfg.TelegramBotToken, cfg.TelegramBotSecret)

	txRepo := repository.NewTransactionRepository(db)
	txHandler := handlers.NewTransactionHandler(txRepo, groupRepo, activityRepo).
		WithTelegram(telegramRepo, cfg.TelegramBotToken).
		WithCreditAndLoans(creditRepo, loanRepo)

	catRepo := repository.NewCategoryRepository(db)
	catHandler := handlers.NewCategoryHandler(catRepo, groupRepo, activityRepo)

	groupHandler := handlers.NewGroupHandler(groupRepo, activityRepo, inviteRepo, userRepo, authService)

	mcpRepo := repository.NewMCPRepository(db.DB)
	mcpOps := mcp.NewOpsService(txRepo, catRepo, groupRepo, creditRepo, loanRepo, telegramRepo, mcpRepo, activityRepo)
	mcpAuth := mcp.NewAuthenticator(mcpRepo, authService, cfg.TelegramBotSecret)
	mcpServer := mcp.NewServer(mcpAuth, mcpOps)

	telegramHandler.WithMCP(mcpRepo, func(ctx context.Context, req models.TelegramPayBillRequest) (*models.Transaction, error) {
		actor, err := mcpRepo.ResolveTelegramActor(ctx, req.TelegramUserID, req.TelegramChatID)
		if err != nil {
			return nil, err
		}
		if actor.GroupRole == models.RoleViewer {
			return nil, fmt.Errorf("insufficient group permissions (EDITOR required)")
		}
		return mcpOps.PayPendingBillWithSync(ctx, actor, req)
	}).WithDailyDigestHook(func(ctx context.Context, refDate string, dryRun bool) (interface{}, error) {
		bkk := time.FixedZone("Asia/Bangkok", 7*60*60)
		ref := time.Now().In(bkk)
		if refDate != "" {
			if parsed, err := time.ParseInLocation("2006-01-02", refDate, bkk); err == nil {
				ref = parsed
			}
		}
		return mcpOps.RunDailyDigestCron(ctx, cfg.TelegramBotToken, ref, dryRun)
	})
	txHandler.WithMCPOps(mcpOps.CloneMonth, mcpOps.BatchUpdateTransactions)

	httpRouter := router.New(authService, authHandler, adminHandler, txHandler, catHandler, groupHandler, loanHandler, creditHandler, telegramHandler, mcpServer)
	// Configure HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      httpRouter,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on http://localhost:%s", cfg.ServerPort)
		log.Printf("API endpoints:")
		log.Printf("  POST   /auth/login")
		log.Printf("  POST   /auth/register")
		log.Printf("  GET    /api/transactions")
		log.Printf("  GET    /api/categories")
		log.Printf("  GET    /api/me/group")
		log.Printf("  GET    /api/me/activity")
		log.Printf("  GET    /api/admin/users")
		log.Printf("  GET    /health")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal %s, shutting down gracefully...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
