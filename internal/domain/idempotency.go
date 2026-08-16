package domain

import "strings"

func IdempotencyScope(organizationID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
