package input

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func Call(day string, session string) ([]byte, error) {
	uri := fmt.Sprintf("https://adventofcode.com/2026/day/%s/input", day)

	slog.Debug("Calling puzzle input", "uri", uri)

	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		slog.Warn("Failed creating request", "error", err)
		return nil, fmt.Errorf("failed creating request: %w", err)
	}

	req.Header.Add("Cookie", "session="+session)

	client := &http.Client{Timeout: 15 * time.Second}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed after %s: %w", time.Since(start), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	slog.Info("Puzzle input received", "bytes", len(body), "duration_ms", time.Since(start).Milliseconds())
	return body, nil
}

func ParseInts(data []byte) ([]int, error) {
	fields := strings.Fields(string(data))
	nums := make([]int, 0, len(fields))

	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("parsing %q: %w", f, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
