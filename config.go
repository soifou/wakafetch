package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sahaj-b/wakafetch/ui"
)

func extractValue(line string) string {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[1])
	}

	return ""
}

func getAPIKeyFromVault(vaultCmd string) (string, error) {
	if vaultCmd == "" {
		return "", fmt.Errorf("vault command is empty")
	}

	cmdParts := strings.Fields(vaultCmd)
	if len(cmdParts) == 0 {
		return "", fmt.Errorf("api_key_vault_cmd %q: no command", vaultCmd)
	}

	cmd := exec.Command(cmdParts[0], cmdParts[1:]...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("api_key_vault_cmd %q: %w", vaultCmd, err)
	}

	key := strings.TrimSpace(string(out))
	if key == "" {
		return "", fmt.Errorf("api_key_vault_cmd %q: empty output", vaultCmd)
	}

	return key, nil
}

func parseConfig() (string, string, error) {
	configPath := getConfigPath()

	file, err := os.Open(configPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var apiURL, apiKey, vaultCmd string

	// Fetch api key from env var. If existing in the config file then it takes
	// precedence over the env var.
	apiKey = os.Getenv("WAKATIME_API_KEY")

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		switch {
		case strings.HasPrefix(line, "api_url"):
			apiURL = extractValue(line)
		case strings.HasPrefix(line, "api_key_vault_cmd"):
			vaultCmd = extractValue(line)
		case strings.HasPrefix(line, "api_key"):
			apiKey = extractValue(line)
		}

		if apiURL != "" && (apiKey != "" || vaultCmd != "") {
			break
		}
	}

	if apiURL == "" {
		return "", "", fmt.Errorf("api_url not found in config")
	}

	if vaultCmd != "" {
		apiKey, err = getAPIKeyFromVault(vaultCmd)
		if err != nil {
			return "", "", err
		}
	}

	if apiKey == "" {
		return "", "", fmt.Errorf("neither api_key nor api_key_vault_cmd found in config")
	}

	parsedURL, err := url.Parse(strings.TrimSpace(apiURL))
	if err != nil {
		return "", "", fmt.Errorf("invalid api_url: %w", err)
	}

	// We assume that if the URL does not contain "api.wakatime.com", the user is using Wakapi,
	// an open-source, self-hosted alternative backend to WakaTime.
	// Wakapi implements a compatible API but requires this path segment to access the WakaTime-compatible endpoints.
	if !strings.Contains(parsedURL.Host, "api.wakatime.com") {
		parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/") + "/compat/wakatime"
	}

	return parsedURL.String(), apiKey, nil
}

func getConfigPath() string {
	wakatimeHome := os.Getenv("WAKATIME_HOME")
	if wakatimeHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			ui.Errorln("Error getting home directory: %v\n", err)
		}
		wakatimeHome = homeDir
	}

	configPath := filepath.Join(wakatimeHome, ".wakatime.cfg")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		ui.Errorln("Error, config file does not exist: %s\n", configPath)
	}

	return configPath
}
