// @title HCMOSI Backend API
// @version 1.0
// @description API untuk HCMOSI
// @termsOfService http://swagger.io/terms/
// @contact.name Gustian Prayoga Januar
// @contact.email gustianprayoga305@gmail.com
// @host humadify.oemahsolution.com
// @BasePath /
// @schemes https
// @securityDefinitions.apikey BearerToken
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token. Example: "Bearer {token}"
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"humadify/config"
	"humadify/database"
	"humadify/internal/models"
	"humadify/internal/routes"
	"humadify/internal/utils"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

const (
	defaultPort        = "9090"
	shutdownTimeout    = 10 * time.Second
	healthcheckTimeout = 3 * time.Second
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := runHealthcheck(); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := config.LoadConfig(); err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	location, err := time.LoadLocation(config.Cfg.Timezone)
	if err != nil {
		return fmt.Errorf("load timezone %q: %w", config.Cfg.Timezone, err)
	}
	time.Local = location

	ctx := context.Background()
	db, err := database.ConnectPostgres(ctx)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database pool: %w", err)
	}
	defer sqlDB.Close()

	if err := database.Migrate(db); err != nil {
		return err
	}
	if err := utils.SeedPackages(db); err != nil {
		return fmt.Errorf("seed packages: %w", err)
	}
	if err := utils.SyncDefaultPermissions(db); err != nil {
		return fmt.Errorf("sync default permissions: %w", err)
	}

	redisClient, err := database.ConnectRedis(ctx)
	if err != nil {
		return err
	}
	defer redisClient.Close()

	if _, err := database.InitFirebase(ctx); err != nil {
		return err
	}
	if _, err := database.InitMinio(ctx); err != nil {
		return err
	}

	enforcer, err := config.InitCasbin(db)
	if err != nil {
		return err
	}

	scheduler, err := startLeaveBalanceScheduler(db, location)
	if err != nil {
		return err
	}
	defer scheduler.Stop()

	router := routes.SetupRouter(db, enforcer)
	server := &http.Server{
		Addr:              ":" + config.Cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("server started: env=%s address=%s", config.Cfg.AppEnv, server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-stopContext.Done():
		log.Print("shutdown signal received")
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Print("server stopped")
	return nil
}

func startLeaveBalanceScheduler(db *gorm.DB, location *time.Location) (*cron.Cron, error) {
	scheduler := cron.New(cron.WithLocation(location))
	if _, err := scheduler.AddFunc("0 0 1 * *", func() {
		if err := refreshLeaveBalances(db, time.Now().In(location)); err != nil {
			log.Printf("[ERROR] refresh leave balances: %v", err)
		}
	}); err != nil {
		return nil, fmt.Errorf("register leave balance scheduler: %w", err)
	}
	scheduler.Start()
	return scheduler, nil
}

func refreshLeaveBalances(db *gorm.DB, now time.Time) error {
	result := db.Model(&models.LeaveBalance{}).
		Where("used <> 0 OR year <> ?", now.Year()).
		Updates(map[string]any{
			"used":       0,
			"year":       now.Year(),
			"updated_at": now,
		})
	if result.Error != nil {
		return result.Error
	}
	log.Printf("leave balances refreshed: %d rows", result.RowsAffected)
	return nil
}

func runHealthcheck() error {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = defaultPort
	}

	client := &http.Client{Timeout: healthcheckTimeout}
	response, err := client.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return fmt.Errorf("healthcheck request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck returned status %d", response.StatusCode)
	}
	return nil
}
