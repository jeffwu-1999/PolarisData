package plugin

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu     sync.RWMutex
	components map[string]Component
}

func NewRegistry() *Registry {
	return &Registry{
		components: make(map[string]Component),
	}
}

func (r *Registry) Register(comp Component) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := comp.Name()
	if _, exists := r.components[name]; exists {
		return fmt.Errorf("component %q already registered", name)
	}
	r.components[name] = comp
	return nil
}

func (r *Registry) MustRegister(comp Component) {
	if err := r.Register(comp); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(name string) (Component, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	comp, ok := r.components[name]
	return comp, ok
}

func (r *Registry) List() []Component {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Component, 0, len(r.components))
	for _, comp := range r.components {
		result = append(result, comp)
	}
	return result
}
