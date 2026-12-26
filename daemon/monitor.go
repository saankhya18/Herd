package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func freeGPUs(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "nvidia-smi",
		"--query-gpu=uuid", "--format=csv,noheader").Output()
	if err != nil {
		return nil, fmt.Errorf("discover GPUs: %w", err)
	}

	gpus := strings.Fields(string(out))

	out, err = exec.CommandContext(ctx, "docker", "ps", "--all",
		"--filter", "label=herd.gpus",
		"--filter", "status=created",
		"--filter", "status=running",
		"--filter", "status=paused",
		"--filter", "status=restarting",
		"--filter", "status=removing",
		"--format", `{{.Label "herd.gpus"}}`).Output()
	if err != nil {
		return nil, fmt.Errorf("list allocated GPUs: %w", err)
	}

	used := make(map[string]bool)

	for _, line := range strings.Fields(string(out)) {
		for _, gpu := range strings.Split(line, ",") {
			used[gpu] = true
		}
	}

	var free []string

	for _, gpu := range gpus {
		if !used[gpu] {
			free = append(free, gpu)
		}
	}

	return free, nil
}
