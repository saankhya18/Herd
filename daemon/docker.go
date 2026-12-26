package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

func startContainer(ctx context.Context, image string, gpus []string) (string, error) {
	name := "herd-" + rand.Text()

	args := []string{"run", "--detach", "--pull=never", "--name", name}

	if len(gpus) > 0 {
		args = append(args, "--label", "herd.gpus="+strings.Join(gpus, ","))

		for _, gpu := range gpus {
			args = append(args, "--device", "nvidia.com/gpu="+gpu)
		}
	}

	args = append(args, image)

	out, err := exec.CommandContext(ctx, "docker", args...).Output()

	if err == nil && ctx.Err() == nil {
		return strings.TrimSpace(string(out)), nil
	}

	var exitErr *exec.ExitError
	if ctx.Err() != nil {
		err = ctx.Err()
	} else if errors.As(err, &exitErr) {
		err = fmt.Errorf("docker run: %w: %s", err,
			strings.TrimSpace(string(exitErr.Stderr)))
	}

	// Docker may create a container before the CLI is cancelled.
	cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if out, rmErr := exec.CommandContext(cleanup, "docker", "rm",
		"--force", "--volumes", name).CombinedOutput(); rmErr != nil {
		log.Printf("cleanup %s: %v: %s", name, rmErr, out)
	}

	return "", err
}
