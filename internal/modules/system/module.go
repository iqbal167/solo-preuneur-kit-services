package system

import (
	"database/sql"

	"github.com/iqbal167/solo-preuneur-kit-services/internal/config"
	systemHttp "github.com/iqbal167/solo-preuneur-kit-services/internal/modules/system/transport/http"
)

// Module represents the system module for health and info endpoints
type Module struct {
	HTTPHandler *systemHttp.SystemHandler
}

// New creates a new system module instance
func New(config *config.Config, db *sql.DB) *Module {
	httpHandler := systemHttp.NewSystemHandler(config, db)

	return &Module{
		HTTPHandler: httpHandler,
	}
}
