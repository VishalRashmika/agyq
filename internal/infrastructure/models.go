package infrastructure

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"agyq/internal/application"
)

var (
	ansiEscapeRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	modelSlugRegex  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]*$`)
)

// ListAgyModels executes `<binary> models` and parses the available model options.
func ListAgyModels(ctx context.Context, binary string) ([]application.ModelOption, error) {
	if binary == "" {
		binary = FindAgyBinary()
	}

	tCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(tCtx, binary, "models")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return nil, fmt.Errorf("agy models failed: %w (%s)", err, errMsg)
		}
		return nil, fmt.Errorf("agy models failed: %w", err)
	}

	models := ParseAgyModelsOutput(stdout.String())
	if len(models) == 0 {
		return nil, fmt.Errorf("agy models returned no parseable models")
	}
	return models, nil
}

// ParseAgyModelsOutput parses tabular stdout from `agy models` into ModelOption entries.
func ParseAgyModelsOutput(raw string) []application.ModelOption {
	var options []application.ModelOption
	seen := make(map[string]bool)

	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		// Handle spinner carriage returns if any landed in stdout
		if idx := strings.LastIndex(line, "\r"); idx >= 0 {
			line = line[idx+1:]
		}
		line = ansiEscapeRegex.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "fetching ") || strings.HasPrefix(lower, "available ") || strings.HasPrefix(lower, "error") {
			continue
		}

		var id, label string
		if tabIdx := strings.IndexByte(line, '\t'); tabIdx > 0 {
			id = strings.TrimSpace(line[:tabIdx])
			label = strings.TrimSpace(line[tabIdx+1:])
		} else {
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			id = fields[0]
			if len(fields) > 1 {
				label = strings.TrimSpace(strings.Join(fields[1:], " "))
			}
		}

		if !modelSlugRegex.MatchString(id) {
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		options = append(options, application.ModelOption{
			ID:    id,
			Label: label,
		})
	}
	return options
}
