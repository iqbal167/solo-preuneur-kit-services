package system

import (
	systemHttp "github.com/iqbal167/solo-preuneur-kit-services/internal/modules/system/transport/http"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
)

type Module struct {
	handler *systemHttp.SystemHandler
}

func (m *Module) Name() string {
	return "system"
}

func (m *Module) RegisterRoutes(r router.RouteGroup) {
	r.GET("/", m.handler.InfoHandler)
	r.GET("/health", m.handler.HealthHandler)
}
