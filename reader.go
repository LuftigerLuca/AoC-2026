package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func Call(day string, session string) ([]byte, error) {
	uri := fmt.Sprintf("https://adventofcode.com/2026/day/%s/input", day)

	slog.Debug("Calling puzzle input", "uri", uri)

	req, err := http.NewRequest("GET", uri, nil)
	if err != nil {
		slog.Warn("Failed creating request", "error", err)
	}

	req.Header.Add("Cookie", "session="+session)

	client := &http.Client{}

	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil {
		slog.Warn("Request failed", "duration_ms", duration.Milliseconds(), "error", err)
	}

	defer func() {
		if cErr := resp.Body.Close(); cErr != nil && err == nil {
			err = cErr
		}
	}()

	slog.Info("Puzzle input received", "status", resp.StatusCode, "duration_ms", duration.Milliseconds())

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read API response: %w", err)
	}

	return body, nil
}
