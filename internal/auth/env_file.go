package auth

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// UpdateEnvFile updates or appends key=value pairs in a .env file while preserving other entries.
func UpdateEnvFile(path string, updates map[string]string) error {
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read .env: %w", err)
	}

	seen := make(map[string]bool, len(updates))
	for i, line := range lines {
		key, ok := parseEnvKey(line)
		if !ok {
			continue
		}
		if value, exists := updates[key]; exists {
			lines[i] = key + "=" + value
			seen[key] = true
		}
	}

	for key, value := range updates {
		if seen[key] {
			continue
		}
		lines = append(lines, key+"="+value)
	}

	var buf bytes.Buffer
	for i, line := range lines {
		if i > 0 {
			buf.WriteByte('\n')
		}
		buf.WriteString(line)
	}
	buf.WriteByte('\n')

	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write .env: %w", err)
	}
	return nil
}

func parseEnvKey(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", false
	}
	key, _, ok := strings.Cut(trimmed, "=")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(key), true
}
