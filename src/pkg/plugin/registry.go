package plugin

import (
	"fmt"
	"sync"
)

// globalRegistry stores all registered plugins.
var (
	globalRegistry = make(map[string]*Plugin)
	registryMutex  sync.RWMutex
)

// Register adds a plugin to the global registry.
// This is typically called from plugin packages' init() functions.
// Panics if a plugin with the same ID is already registered.
func Register(p *Plugin) {
	registryMutex.Lock()
	defer registryMutex.Unlock()

	if p.ID == "" {
		panic("plugin ID cannot be empty")
	}

	if _, exists := globalRegistry[p.ID]; exists {
		panic(fmt.Sprintf("duplicate plugin registration: %s", p.ID))
	}

	globalRegistry[p.ID] = p
}

// Get retrieves a plugin by ID.
// Returns the plugin and true if found, nil and false otherwise.
func Get(id string) (*Plugin, bool) {
	registryMutex.RLock()
	defer registryMutex.RUnlock()

	p, ok := globalRegistry[id]
	return p, ok
}

// List returns all registered plugins.
// The returned slice is a copy and safe to modify.
func List() []*Plugin {
	registryMutex.RLock()
	defer registryMutex.RUnlock()

	plugins := make([]*Plugin, 0, len(globalRegistry))
	for _, p := range globalRegistry {
		plugins = append(plugins, p)
	}
	return plugins
}

// GlobalRegistry returns a copy of the registry map.
// This is primarily for passing to the executor.
func GlobalRegistry() map[string]*Plugin {
	registryMutex.RLock()
	defer registryMutex.RUnlock()

	copy := make(map[string]*Plugin, len(globalRegistry))
	for k, v := range globalRegistry {
		copy[k] = v
	}
	return copy
}
