package input

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func Call(day string) ([]byte, error) {
	uri := fmt.Sprintf("https://adventofcode.com/2026/day/%s/input", day)
	session := os.Getenv("AOC_SESSION")

	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, fmt.Errorf("failed creating request: %w", err)
	}
	req.Header.Add("Cookie", "session="+session)

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			slog.Warn("failed closing response stream", "error", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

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

func ParseForest(data []byte) [][]string {
	fields := strings.Fields(string(data))
	n := len(fields)

	forest := make([][]string, n)
	for i, f := range fields {
		forest[i] = strings.Split(f, "")
	}

	return forest
}
