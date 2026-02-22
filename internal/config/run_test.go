package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRunConfigFromFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "run.json")
	contents := `{
		"repo": "./repo",
		"test_command": "go test ./...",
		"bench_command": "go test -bench . ./...",
		"goal": "p95 -20%",
		"max_iterations": 7
	}`
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := LoadRunConfig(RunLoadInput{ConfigPath: configPath})
	if err != nil {
		t.Fatalf("LoadRunConfig returned error: %v", err)
	}

	if cfg.RepoPathOrURL != "./repo" {
		t.Fatalf("expected repo ./repo, got %q", cfg.RepoPathOrURL)
	}
	if cfg.TestCommand != "go test ./..." {
		t.Fatalf("expected test command override, got %q", cfg.TestCommand)
	}
	if cfg.BenchCommand != "go test -bench . ./..." {
		t.Fatalf("expected bench command override, got %q", cfg.BenchCommand)
	}
	if cfg.Goal != "p95 -20%" {
		t.Fatalf("expected goal p95 -20%%, got %q", cfg.Goal)
	}
	if cfg.MaxIterations != 7 {
		t.Fatalf("expected max iterations 7, got %d", cfg.MaxIterations)
	}
}

func TestLoadRunConfigFlagOverrides(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "run.json")
	contents := `{
		"repo": "./repo-from-file",
		"test_command": "go test ./...",
		"bench_command": "go test -bench . ./...",
		"goal": "p95 -20%",
		"max_iterations": 7
	}`
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := LoadRunConfig(RunLoadInput{
		ConfigPath:    configPath,
		RepoPathOrURL: "./repo-from-flag",
		TestCommand:   "go test ./internal/...",
		BenchCommand:  "go test -bench BenchmarkHotPath ./internal/...",
		Goal:          "throughput +30%",
		MaxIterations: 3,
	})
	if err != nil {
		t.Fatalf("LoadRunConfig returned error: %v", err)
	}

	if cfg.RepoPathOrURL != "./repo-from-flag" {
		t.Fatalf("expected repo from flag, got %q", cfg.RepoPathOrURL)
	}
	if cfg.TestCommand != "go test ./internal/..." {
		t.Fatalf("expected test command from flag, got %q", cfg.TestCommand)
	}
	if cfg.BenchCommand != "go test -bench BenchmarkHotPath ./internal/..." {
		t.Fatalf("expected bench command from flag, got %q", cfg.BenchCommand)
	}
	if cfg.Goal != "throughput +30%" {
		t.Fatalf("expected goal from flag, got %q", cfg.Goal)
	}
	if cfg.MaxIterations != 3 {
		t.Fatalf("expected max iterations from flag, got %d", cfg.MaxIterations)
	}
}

func TestLoadRunConfigUsesDefaultMaxIterations(t *testing.T) {
	t.Parallel()

	cfg, err := LoadRunConfig(RunLoadInput{})
	if err != nil {
		t.Fatalf("LoadRunConfig returned error: %v", err)
	}
	if cfg.MaxIterations != DefaultMaxIterations {
		t.Fatalf("expected default max iterations %d, got %d", DefaultMaxIterations, cfg.MaxIterations)
	}
}

func TestLoadRunConfigRejectsInvalidMaxIterations(t *testing.T) {
	t.Parallel()

	_, err := LoadRunConfig(RunLoadInput{MaxIterations: -1})
	if err == nil {
		t.Fatal("expected error for invalid max_iterations, got nil")
	}
}
