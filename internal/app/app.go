package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/database"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/auth"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/system"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/events"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/middleware"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/tracing"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/storage"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Application represents the main application with all dependencies
type Application struct {
	config         *config.Config
	logger         *slog.Logger
	storageManager *storage.Manager
	dbManager      *database.Manager
	moduleRegistry *modules.Registry
	eventBus       events.EventBus
	tracerShutdown func() // Add tracer shutdown function
}

// Dependencies holds all external dependencies for the application
type Dependencies struct {
	Config *config.Config
	Logger *slog.Logger
}

// New creates a new application instance with all dependencies initialized
func New(ctx context.Context, deps Dependencies) (*Application, error) {
	app := &Application{
		config: deps.Config,
		logger: deps.Logger,
	}

	// Initialize tracer
	otlpEndpoint := "localhost:4317" // default
	if endpoint := os.Getenv("OTLP_ENDPOINT"); endpoint != "" {
		otlpEndpoint = endpoint
	}
	shutdown, err := tracing.InitTracer("solo-preneur-kit-services", otlpEndpoint)
	if err != nil {
		app.logger.Warn("Failed to initialize tracer", "error", err)
	} else {
		app.logger.Info("Tracer initialized successfully")
		// Store shutdown function for later cleanup
		app.tracerShutdown = shutdown
	}

	// Initialize database manager
	app.Initialize()

	// Initialize database
	if err := app.initDatabase(ctx); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize shared components
	if err := app.initSharedComponents(); err != nil {
		return nil, fmt.Errorf("failed to initialize shared components: %w", err)
	}

	// Initialize modules
	if err := app.initModules(); err != nil {
		return nil, fmt.Errorf("failed to initialize modules: %w", err)
	}

	app.logger.Info("Application initialized successfully")
	return app, nil
}

// HTTPHandler returns the configured HTTP handler
func (app *Application) HTTPHandler() http.Handler {
	// Create router using factory
	factory := router.NewFactory()
	r := factory.CreateDefault()

	// Add middleware (Chi-specific for now, but can be abstracted)
	r.Use(tracing.TracingMiddleware)
	r.Use(middleware.JSONLogger(app.logger))
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   app.config.CORS.AllowedOrigins,
		AllowedMethods:   app.config.CORS.AllowedMethods,
		AllowedHeaders:   app.config.CORS.AllowedHeaders,
		AllowCredentials: app.config.CORS.AllowCredentials,
		MaxAge:           app.config.CORS.MaxAge,
	}))

	// Register system routes (health, info)
	if systemModule, exists := app.moduleRegistry.Get("system"); exists {
		systemModule.RegisterRoutes(r)
	}

	// Basic health check if system module not available
	r.GET("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"solo-preneur-kit-services"}`))
	})

	// Register API routes
	r.Group("/api/v1", func(api router.RouteGroup) {
		// Register all modules except system
		for name, module := range app.moduleRegistry.GetAll() {
			if name != "system" {
				module.RegisterRoutes(api)
			}
		}
	})

	return r
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown(ctx context.Context) error {
	app.logger.Info("Shutting down application...")

	// Shutdown tracer first to flush traces
	if app.tracerShutdown != nil {
		app.tracerShutdown()
	}

	// Close database connections
	if app.dbManager != nil {
		if err := app.dbManager.Close(); err != nil {
			app.logger.Error("Failed to close database connections", "error", err)
			return fmt.Errorf("failed to close database: %w", err)
		}
	}

	app.logger.Info("Application shutdown completed")
	return nil
}

// Initialize creates database and storage managers
func (app *Application) Initialize() {
	app.storageManager = storage.NewManager()
	app.dbManager = database.NewManager()
}

// addModuleFactories adds all module factories to the registry
func (app *Application) addModuleFactories() {
	// Add system module factory
	app.moduleRegistry.AddFactory(&system.Factory{})
	// Add auth module factory
	app.moduleRegistry.AddFactory(&auth.Factory{})
}

// initDatabase initializes database connections using unified manager
func (app *Application) initDatabase(ctx context.Context) error {
	// Configure storage first
	dbStorageConfig := app.config.Storages.Database.ToStorageConfig()
	if err := app.storageManager.AddStorage("postgres", "postgres", dbStorageConfig); err != nil {
		return fmt.Errorf("failed to add postgres storage: %w", err)
	}

	// Connect to storage
	if err := app.storageManager.Connect(ctx, "postgres"); err != nil {
		return fmt.Errorf("failed to connect to postgres storage: %w", err)
	}

	// Configure database
	dbConfig := &storage.Config{
		Host:            app.config.Storages.Database.Host,
		Port:            app.config.Storages.Database.Port,
		Username:        app.config.Storages.Database.User,
		Password:        app.config.Storages.Database.Password,
		Database:        app.config.Storages.Database.Name,
		MaxConns:        25,
		MinConns:        5,
		ConnMaxLifetime: 5 * time.Minute,
		Options: map[string]interface{}{
			"sslmode": app.config.Storages.Database.SSLMode,
		},
	}

	// Setup database using unified manager
	if err := app.dbManager.Setup(ctx, "primary", dbConfig); err != nil {
		return fmt.Errorf("failed to setup database: %w", err)
	}

	app.logger.Info("Database connection established", "driver", app.config.Storages.Database.Driver)
	return nil
}

// initSharedComponents initializes shared components like event bus
func (app *Application) initSharedComponents() error {
	app.eventBus = events.NewEventBus(app.logger)
	app.logger.Debug("Shared components initialized")
	return nil
}

// initModules initializes all application modules using registry pattern
func (app *Application) initModules() error {
	// Get SQL database connection
	db, err := app.dbManager.DB("primary")
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}

	// Get GORM database connection
	gormDB, err := app.dbManager.Gorm("primary")
	if err != nil {
		return fmt.Errorf("failed to get GORM connection: %w", err)
	}

	// Create module dependencies
	moduleDeps := &modules.Dependencies{
		Config:    app.config,
		Logger:    app.logger,
		Storage:   app.storageManager,
		DB:        db,
		GormDB:    gormDB,
		DBManager: app.dbManager,
		EventBus:  app.eventBus,
	}

	// Create and initialize module registry
	app.moduleRegistry = modules.NewRegistry(moduleDeps)

	// Add module factories
	app.addModuleFactories()

	// Initialize all modules
	if err := app.moduleRegistry.InitializeAll(); err != nil {
		return fmt.Errorf("failed to initialize modules: %w", err)
	}

	app.logger.Debug("All modules initialized via registry")
	return nil
}
