package auth

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	cfg "deploy_template/internal"
)

// TokenPair holds OAuth tokens returned after interactive login.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// Login loads the DEPLOY URL from config, opens it in the browser for SSO, and saves
// tokens to .env after the user completes login on the local helper page.
func Login(ctx context.Context, projectEnv, region string) error {

	// Load environment variables
	cfg.LoadEnv()

	// load the config YAML file
	config := cfg.LoadConfig(projectEnv, region)
	loginURL, err := deployURLFromConfig(config, projectEnv, region)
	if err != nil {
		return err
	}

	// Start the interactive login
	fmt.Printf("Starting DEPLOY SSO login for %s (%s)...\n", projectEnv, region)

	tokens, err := InteractiveLogin(ctx, loginURL)
	if err != nil {
		return err
	}
	if tokens.AccessToken == "" {
		return fmt.Errorf("login succeeded but access token is empty")
	}

	updates := map[string]string{
		"ACCESS_TOKEN":     tokens.AccessToken,
		"DEPLOY_PROJECT_ENV": projectEnv,
		"DEPLOY_REGION":      region,
	}
	if tokens.RefreshToken != "" {
		updates["REFRESH_TOKEN"] = tokens.RefreshToken
	}

	if settings, settingsErr := SettingsFromAccessToken(tokens.AccessToken, config.Login.Scopes); settingsErr == nil {
		updates["DEPLOY_CLIENT_ID"] = settings.ClientID
		updates["DEPLOY_TENANT_ID"] = settings.TenantID
	} else if tenantID := ParseTenantFromAuthURL(config.AuthUrl); tenantID != "" {
		updates["DEPLOY_TENANT_ID"] = tenantID
	}

	if err := UpdateEnvFile(".env", updates); err != nil {
		return err
	}

	fmt.Println("Login successful. ACCESS_TOKEN and REFRESH_TOKEN saved to .env")
	return nil
}

func deployURLFromConfig(config cfg.Config, projectEnv, region string) (string, error) {
	loginURL := strings.TrimSpace(config.WebUrl)
	if loginURL == "" {
		return "", fmt.Errorf("base_url is missing from config/%s/%s_%s_config.yaml", projectEnv, projectEnv, region)
	}
	return loginURL, nil
}

// InteractiveLogin opens the DEPLOY website for SSO and collects tokens through a
// local callback page. The user signs in with their corporate email in the browser,
// then pastes the tokens copied from the DEPLOY session into the local form.
func InteractiveLogin(ctx context.Context, loginURL string) (TokenPair, error) {

	// Setup a local server for getting the access token and refresh token
	// The local server is needed that cannot directly get those tokens from calling the DEPLOY login page
	loginURL = strings.TrimSpace(loginURL)
	if loginURL == "" {
		return TokenPair{}, fmt.Errorf("login URL is required")
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return TokenPair{}, fmt.Errorf("start local login server: %w", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	callbackURL := fmt.Sprintf("http://127.0.0.1:%d", port)

	// Initialize channel buffers with size 1
	pairCh := make(chan TokenPair, 1)
	errCh := make(chan error, 1)

	// Setup handler for the local login page
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := loginPageTemplate.Execute(w, loginPageData{
			LoginURL:    loginURL,
			CallbackURL: callbackURL,
		}); err != nil {
			http.Error(w, "render login page", http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		accessToken := strings.TrimSpace(r.FormValue("access_token"))
		refreshToken := strings.TrimSpace(r.FormValue("refresh_token"))
		if accessToken == "" {
			http.Error(w, "access_token is required", http.StatusBadRequest)
			return
		}

		select {
		case pairCh <- TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, loginSuccessHTML)
		default:
			http.Error(w, "login already completed", http.StatusConflict)
		}
	})

	// Start a HTTP server in a separate goroutine and return errors if any
	srv := &http.Server{Handler: mux}
	go func() {
		if serveErr := srv.Serve(listener); serveErr != nil && serveErr != http.ErrServerClosed {
			select {
			case errCh <- fmt.Errorf("login server: %w", serveErr):
			default:
			}
		}
	}()

	fmt.Println()
	fmt.Printf("DEPLOY login helper running at %s\n", callbackURL)
	fmt.Printf("Follow the steps in %s\n", callbackURL)
	fmt.Println("Sign in with your corporate email, then paste your tokens into the helper page.")
	fmt.Println()

	// open browsers to get the access tokens and refresh tokens
	tryOpenBrowser(loginURL)
	tryOpenBrowser(callbackURL)

	select {
	case pair := <-pairCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return pair, nil
	case err := <-errCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return TokenPair{}, err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return TokenPair{}, ctx.Err()
	}
}

func tryOpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}
