package inmemory

import (
	"fmt"
	"main_queue/internal/dto"
	"main_queue/internal/repository"

	"sync"
)

func GetRulesOfNamespace(namespace string) (dto.NamespaceRules, error) {
	mu.RLock()
	defer mu.RUnlock()

	rules, ok := namespaceToRules[namespace]

	if !ok {
		return dto.NamespaceRules{},
			fmt.Errorf("rules for namespace %s not found %w", namespace, repository.ErrRecordNotFound)
	}

	return rules, nil
}

func SetRulesOfNamespace(_namespaceToRules map[string]dto.NamespaceRules) {
	mu.Lock()
	defer mu.Unlock()

	namespaceToRules = _namespaceToRules
}

var mu sync.RWMutex
var namespaceToRules = make(map[string]dto.NamespaceRules)
