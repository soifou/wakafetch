package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/sahaj-b/wakafetch/ui"
)

func parseConfig() (string, string, error) {
	configPath := getConfigPath()

	file, err := os.Open(configPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var apiURL, apiKey string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "api_url") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				apiURL = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(line, "api_key") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				apiKey = strings.TrimSpace(parts[1])
			}
		}

		if apiURL != "" && apiKey != "" {
			break
		}
	}

	if apiURL == "" {
		return "", "", fmt.Errorf("api_url not found in config")
	}

	if apiKey == "" {
		return "", "", fmt.Errorf("api_key not found in config")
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
