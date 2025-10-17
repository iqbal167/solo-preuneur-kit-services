package modules

import (
	"database/sql"
	"log/slog"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/database"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/shared/events"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/storage"
	"gorm.io/gorm"
)

// Dependencies holds all dependencies needed by modules
type Dependencies struct {
	Config    *config.Config
	Logger    *slog.Logger
	Storage   *storage.Manager
	DB        *sql.DB
	GormDB    *gorm.DB
	DBManager *database.Manager
	EventBus  events.EventBus
}

// Module represents a generic module interface
type Module interface {
	Name() string
	RegisterRoutes(router router.RouteGroup)
}

// ModuleFactory creates modules with dependencies
type ModuleFactory interface {
	Create(deps *Dependencies) (Module, error)
	Name() string
}
