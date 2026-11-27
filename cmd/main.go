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
	"humadify/internal/pages/services"
	"humadify/internal/routes"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

	// Backfills missing rules and drops stale ones.
	if err := utils.SyncAllPolicies(db, enforcer); err != nil {
		return fmt.Errorf("sync authorization policies: %w", err)
	}

	scheduler, err := startLeaveBalanceScheduler(db, location)
	if err != nil {
		return err
	}
	defer scheduler.Stop()
	leaves := services.NewWorkLeaveManagementService(db, &config.Cfg)
	completeLeaves := func() {
		if err := leaves.AutoCompleteFinishedLeaves(); err != nil {
			log.Printf("[ERROR] complete finished leave: %v", err)
		}
	}
	if _, err := scheduler.AddFunc("5 0 * * *", completeLeaves); err != nil {
		return fmt.Errorf("register leave completion: %w", err)
	}
	completeLeaves()

	// Repairs rules if applying a change to Casbin failed.
	if _, err := scheduler.AddFunc("*/5 * * * *", func() {
		if err := utils.SyncAllPolicies(db, enforcer); err != nil {
			log.Printf("[ERROR] sync authorization policies: %v", err)
		}
	}); err != nil {
		return fmt.Errorf("register policy sync: %w", err)
	}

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
	rollover := func() {
		if err := backfillLeaveBalances(db, time.Now().In(location)); err != nil {
			log.Printf("[ERROR] backfill leave balances: %v", err)
		}
		if err := rolloverLeaveBalances(db, time.Now().In(location)); err != nil {
			log.Printf("[ERROR] rollover leave balances: %v", err)
		}
	}

	scheduler := cron.New(cron.WithLocation(location))
	// Daily rather than once a year: the rollover is idempotent, so a missed or
	// failed run is repaired the next day.
	if _, err := scheduler.AddFunc("0 0 * * *", rollover); err != nil {
		return nil, fmt.Errorf("register leave balance scheduler: %w", err)
	}
	rollover()
	scheduler.Start()
	return scheduler, nil
}

// rolloverLeaveBalances creates this year's balance for every employee who only
// has older ones. Existing rows are never modified, so usage and history stay.
func rolloverLeaveBalances(db *gorm.DB, now time.Time) error {
	year := now.Year()

	var previous []models.LeaveBalance
	if err := db.
		Where("year < ?", year).
		Where("employee_id NOT IN (?)",
			db.Model(&models.LeaveBalance{}).Select("employee_id").Where("year = ?", year)).
		Order("year DESC").
		Find(&previous).Error; err != nil {
		return fmt.Errorf("find leave balances to roll over: %w", err)
	}

	seen := make(map[uuid.UUID]bool, len(previous))
	var created []models.LeaveBalance
	for _, balance := range previous {
		if seen[balance.EmployeeID] {
			continue
		}
		seen[balance.EmployeeID] = true // newest year comes first
		created = append(created, models.LeaveBalance{
			ID:               uuid.New(),
			CompanyProfileID: balance.CompanyProfileID,
			EmployeeID:       balance.EmployeeID,
			Year:             year,
			MaxQuantity:      balance.MaxQuantity,
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}
	if len(created) == 0 {
		return nil
	}

	// Another instance may have inserted the same rows in the meantime.
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&created, 500).Error; err != nil {
		return fmt.Errorf("create leave balances: %w", err)
	}
	log.Printf("leave balances created for %d: %d rows", year, len(created))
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

// backfillLeaveBalances gives employees that never had a balance the default one.
func backfillLeaveBalances(db *gorm.DB, now time.Time) error {
	var employees []models.Employee
	if err := db.Select("id", "company_profile_id").
		Where("id NOT IN (?)", db.Model(&models.LeaveBalance{}).Select("employee_id")).
		Find(&employees).Error; err != nil {
		return fmt.Errorf("find employees without leave balance: %w", err)
	}
	if len(employees) == 0 {
		return nil
	}

	balances := make([]models.LeaveBalance, 0, len(employees))
	for _, employee := range employees {
		balances = append(balances, models.LeaveBalance{
			ID:               uuid.New(),
			CompanyProfileID: employee.CompanyProfileID,
			EmployeeID:       employee.ID,
			Year:             now.Year(),
			MaxQuantity:      utils.DefaultLeaveQuota,
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&balances, 500).Error; err != nil {
		return fmt.Errorf("create leave balances: %w", err)
	}
	log.Printf("leave balances backfilled: %d rows", len(balances))
	return nil
}
