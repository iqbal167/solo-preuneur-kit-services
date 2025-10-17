package modules

import "fmt"

// Registry manages module factories and instances
type Registry struct {
	factories map[string]ModuleFactory
	modules   map[string]Module
	deps      *Dependencies
}

// NewRegistry creates a new module registry
func NewRegistry(deps *Dependencies) *Registry {
	return &Registry{
		factories: make(map[string]ModuleFactory),
		modules:   make(map[string]Module),
		deps:      deps,
	}
}

// AddFactory adds a module factory to the registry
func (r *Registry) AddFactory(factory ModuleFactory) {
	r.factories[factory.Name()] = factory
}

// InitializeAll initializes all registered modules
func (r *Registry) InitializeAll() error {
	for name, factory := range r.factories {
		module, err := factory.Create(r.deps)
		if err != nil {
			return fmt.Errorf("failed to create module %s: %w", name, err)
		}
		r.modules[name] = module
	}
	return nil
}

// Get returns a module by name
func (r *Registry) Get(name string) (Module, bool) {
	module, exists := r.modules[name]
	return module, exists
}

// GetAll returns all modules
func (r *Registry) GetAll() map[string]Module {
	return r.modules
}
