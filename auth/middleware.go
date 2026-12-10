package auth

import (
	"context"
	"strings"
)

type contextKey string

const UserIDContextKey contextKey = "auth_user_id"

func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(string)
	if !ok || strings.TrimSpace(userID) == "" {
		return "", false
	}
	return userID, true
}
