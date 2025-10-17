package storage

import (
	"fmt"
	"sync"
)

var (
	storages = make(map[string]StorageFunc)
	mu       sync.RWMutex
)

// RegisterStorage registers a storage driver
func RegisterStorage(name string, storage StorageFunc) {
	mu.Lock()
	defer mu.Unlock()
	storages[name] = storage
}

// GetStorage returns a storage by name
func GetStorage(name string) (Storage, error) {
	mu.RLock()
	storageFunc, exists := storages[name]
	mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("storage %s not registered", name)
	}

	return storageFunc(), nil
}

// ListStorages returns all registered storage names
func ListStorages() []string {
	mu.RLock()
	defer mu.RUnlock()

	names := make([]string, 0, len(storages))
	for name := range storages {
		names = append(names, name)
	}
	return names
}
