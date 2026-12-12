package cli

import (
	"context"
	"time"

	"deploy_template/internal/auth"
)

// RunLogin opens the DEPLOY website for SSO and saves tokens to .env in the repo root.
func RunLogin(env string, region string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return auth.Login(ctx, env, region)
}
