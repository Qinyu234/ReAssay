package hybrid

import (
	"time"

	apiB "reassay/internal/alt/user/api"
	apiA "reassay/internal/user/api"
)

func newA(root, token, version string) (server, error) {
	return apiA.New(apiA.Options{Root: root, Token: token, Version: version, TurnRunDeadline: 5 * time.Second})
}

func newB(root, token, version string) (server, error) {
	return apiB.New(apiB.Options{Root: root, Token: token, Version: version, TurnRunDeadline: 5 * time.Second})
}

func newTokenA(root, token string) (server, error) {
	return newA(root, token, hybridVersion)
}

func newTokenB(root, token string) (server, error) {
	return newB(root, token, hybridVersion)
}
