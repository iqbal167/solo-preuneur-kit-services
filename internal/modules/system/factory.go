package system

import (
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules"
	"github.com/iqbal167/solo-preuneur-kit-services/internal/modules/system/transport/http"
)

type Factory struct{}

func (f *Factory) Name() string {
	return "system"
}

func (f *Factory) Create(deps *modules.Dependencies) (modules.Module, error) {
	// Create handler
	handler := http.NewSystemHandler(deps.Config, deps.DB)

	return &Module{
		handler: handler,
	}, nil
}
