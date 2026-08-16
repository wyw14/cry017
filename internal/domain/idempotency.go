package domain

import "strings"

func IdempotencyScope(organizationID, actorID, operation, key string) string {
	parts := []string{organizationID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
