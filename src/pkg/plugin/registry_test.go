package plugin

import (
	"context"
	"testing"
)

func TestRegister_Success(t *testing.T) {
	// Setup
	registryMutex.Lock()
	originalRegistry := globalRegistry
	globalRegistry = make(map[string]*Plugin)
	registryMutex.Unlock()

	defer func() {
		registryMutex.Lock()
		globalRegistry = originalRegistry
		registryMutex.Unlock()
	}()

	// Test
	p := &Plugin{
		ID: "test.plugin",
		Handler: func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
			return nil, nil
		},
	}

	Register(p)

	// Verify
	retrieved, ok := Get("test.plugin")
	if !ok {
		t.Errorf("expected plugin to be registered")
	}
	if retrieved != p {
		t.Errorf("expected retrieved plugin to be the same instance")
	}
}

func TestRegister_DuplicateID(t *testing.T) {
	// Setup
	registryMutex.Lock()
	originalRegistry := globalRegistry
	globalRegistry = make(map[string]*Plugin)
	registryMutex.Unlock()

	defer func() {
		registryMutex.Lock()
		globalRegistry = originalRegistry
		registryMutex.Unlock()
	}()

	p := &Plugin{ID: "test.plugin"}
	Register(p)

	// Test panic
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic for duplicate registration")
		}
	}()

	Register(p)
}

func TestRegister_EmptyID(t *testing.T) {
	// Test panic
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic for empty ID")
		}
	}()

	p := &Plugin{ID: ""}
	Register(p)
}

func TestGet_NotExists(t *testing.T) {
	_, ok := Get("non.existent")
	if ok {
		t.Errorf("expected false for non-existent plugin")
	}
}

func TestList(t *testing.T) {
	// Setup
	registryMutex.Lock()
	originalRegistry := globalRegistry
	globalRegistry = make(map[string]*Plugin)
	registryMutex.Unlock()

	defer func() {
		registryMutex.Lock()
		globalRegistry = originalRegistry
		registryMutex.Unlock()
	}()

	Register(&Plugin{ID: "p1"})
	Register(&Plugin{ID: "p2"})

	list := List()
	if len(list) != 2 {
		t.Errorf("expected list length 2, got %d", len(list))
	}
}

func TestGlobalRegistry(t *testing.T) {
	// Setup
	registryMutex.Lock()
	originalRegistry := globalRegistry
	globalRegistry = make(map[string]*Plugin)
	registryMutex.Unlock()

	defer func() {
		registryMutex.Lock()
		globalRegistry = originalRegistry
		registryMutex.Unlock()
	}()

	Register(&Plugin{ID: "p1"})

	copy := GlobalRegistry()
	if len(copy) != 1 {
		t.Errorf("expected copy length 1, got %d", len(copy))
	}

	// Verify it's a copy
	copy["p2"] = &Plugin{ID: "p2"}
	if _, ok := Get("p2"); ok {
		t.Errorf("modifying copy should not affect global registry")
	}
}
