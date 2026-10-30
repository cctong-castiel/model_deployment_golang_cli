package cli

import (
	"context"
	"time"

	"dsia_template/internal/auth"
)

// RunLogin opens the DSIA website for SSO and saves tokens to .env in the repo root.
func RunLogin(env string, region string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return auth.Login(ctx, env, region)
}
