package auth

import "html/template"

type loginPageData struct {
	LoginURL    string
	CallbackURL string
}

var loginPageTemplate = template.Must(template.New("login").Parse(loginPageHTML))

const loginPageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>DEPLOY CLI Login</title>
  <style>
    body { font-family: sans-serif; max-width: 720px; margin: 2rem auto; line-height: 1.5; }
    label { display: block; margin-top: 1rem; font-weight: 600; }
    textarea { width: 100%; min-height: 96px; font-family: monospace; }
    button { margin-top: 1rem; padding: 0.5rem 1rem; }
    ol { padding-left: 1.25rem; }
    code { background: #f4f4f4; padding: 0.1rem 0.25rem; }
  </style>
</head>
<body>
  <h1>DEPLOY CLI Login</h1>
  <ol>
    <li>Sign in at <a href="{{.LoginURL}}" target="_blank" rel="noopener">{{.LoginURL}}</a> with your corporate email.</li>
    <li>After SSO completes, open browser DevTools (<code>F12</code>) → <strong>Application</strong> → <strong>Local Storage</strong> for the DEPLOY site.</li>
    <li>Copy the <code>access_token</code> and <code>refresh_token</code> values from storage, or copy the Bearer token from any DEPLOY API request in the <strong>Network</strong> tab.</li>
    <li>Paste them below and click Save tokens.</li>
  </ol>
  <form method="POST" action="/submit">
    <button type="submit">Save tokens</button>
    <label for="access_token">Access token</label>
    <textarea id="access_token" name="access_token" required></textarea>
    <label for="refresh_token">Refresh token (optional but recommended)</label>
    <textarea id="refresh_token" name="refresh_token"></textarea>
  </form>
</body>
</html>`

const loginSuccessHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Login successful</title></head>
<body>
  <h1>Login successful</h1>
  <p>Tokens saved. You can close this tab and return to the terminal.</p>
</body>
</html>`
