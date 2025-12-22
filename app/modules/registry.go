package modules

import (
	"github.com/skygenesisenterprise/enterprise-action/pkg/interfaces"
	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// Registry manages module registration and discovery
type Registry struct {
	modules map[string]interfaces.Module
}

// NewRegistry creates a new module registry
func NewRegistry() *Registry {
	return &Registry{
		modules: make(map[string]interfaces.Module),
	}
}

// Register registers a module
func (r *Registry) Register(module interfaces.Module) error {
	name := module.Name()
	if _, exists := r.modules[name]; exists {
		return &ModuleError{
			Type:    "registration",
			Message: "module already registered: " + name,
		}
	}

	r.modules[name] = module
	return nil
}

// Get retrieves a module by name
func (r *Registry) Get(name string) (interfaces.Module, bool) {
	module, exists := r.modules[name]
	return module, exists
}

// GetAll returns all registered modules
func (r *Registry) GetAll() map[string]interfaces.Module {
	result := make(map[string]interfaces.Module)
	for name, module := range r.modules {
		result[name] = module
	}
	return result
}

// GetByType returns modules of a specific type
func (r *Registry) GetByType(moduleType types.ModuleType) []interfaces.Module {
	var result []interfaces.Module
	for _, module := range r.modules {
		if module.Type() == moduleType {
			result = append(result, module)
		}
	}
	return result
}

// ResolveDependencies resolves module dependencies in execution order
func (r *Registry) ResolveDependencies(moduleNames []string) ([]string, error) {
	visited := make(map[string]bool)
	visiting := make(map[string]bool)
	result := make([]string, 0)

	var visit func(string) error
	visit = func(name string) error {
		if visiting[name] {
			return &ModuleError{
				Type:    "dependency",
				Message: "circular dependency detected for module: " + name,
			}
		}

		if visited[name] {
			return nil
		}

		module, exists := r.Get(name)
		if !exists {
			return &ModuleError{
				Type:    "dependency",
				Message: "module not found: " + name,
			}
		}

		visiting[name] = true
		defer delete(visiting, name)

		// Visit dependencies first
		for _, dep := range module.Dependencies() {
			if err := visit(dep); err != nil {
				return err
			}
		}

		visited[name] = true
		result = append(result, name)
		return nil
	}

	for _, name := range moduleNames {
		if err := visit(name); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// ModuleError represents a module-related error
type ModuleError struct {
	Type    string
	Message string
}

func (e *ModuleError) Error() string {
	return e.Message
}
