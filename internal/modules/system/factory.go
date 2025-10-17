package system

import (
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules"
	"github.com/iqbal167/solo-preuneur-kit-services/pkg/router"
)

// Factory creates system modules
type Factory struct{}

// Create creates a system module with dependencies
func (f *Factory) Create(deps *modules.Dependencies) (modules.Module, error) {
	systemModule := New(deps.Config, deps.DB)
	return &ModuleAdapter{systemModule}, nil
}

// Name returns the module name
func (f *Factory) Name() string {
	return "system"
}

// ModuleAdapter adapts system module to generic Module interface
type ModuleAdapter struct {
	*Module
}

func (m *ModuleAdapter) Name() string {
	return "system"
}

func (m *ModuleAdapter) RegisterRoutes(r router.RouteGroup) {
	m.HTTPHandler.RegisterRoutes(r)
}
