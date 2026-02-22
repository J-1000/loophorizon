package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const DefaultMaxIterations = 10

type RunConfig struct {
	RepoPathOrURL string `json:"repo"`
	TestCommand   string `json:"test_command"`
	BenchCommand  string `json:"bench_command"`
	Goal          string `json:"goal"`
	MaxIterations int    `json:"max_iterations"`
}

type RunLoadInput struct {
	ConfigPath    string
	RepoPathOrURL string
	TestCommand   string
	BenchCommand  string
	Goal          string
	MaxIterations int
}

func LoadRunConfig(input RunLoadInput) (RunConfig, error) {
	if input.MaxIterations < 0 {
		return RunConfig{}, errors.New("max_iterations must be greater than 0")
	}

	cfg := RunConfig{MaxIterations: DefaultMaxIterations}

	if input.ConfigPath != "" {
		fromFile, err := loadRunConfigFile(input.ConfigPath)
		if err != nil {
			return RunConfig{}, err
		}
		cfg = mergeRunConfig(cfg, fromFile)
	}

	overrides := RunConfig{
		RepoPathOrURL: input.RepoPathOrURL,
		TestCommand:   input.TestCommand,
		BenchCommand:  input.BenchCommand,
		Goal:          input.Goal,
		MaxIterations: input.MaxIterations,
	}
	cfg = mergeRunConfig(cfg, overrides)

	if cfg.MaxIterations <= 0 {
		return RunConfig{}, errors.New("max_iterations must be greater than 0")
	}

	return cfg, nil
}

func loadRunConfigFile(path string) (RunConfig, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return RunConfig{}, fmt.Errorf("read config file: %w", err)
	}

	var cfg RunConfig
	if err := json.Unmarshal(buf, &cfg); err != nil {
		return RunConfig{}, fmt.Errorf("parse config file: %w", err)
	}
	return cfg, nil
}

func mergeRunConfig(base RunConfig, override RunConfig) RunConfig {
	out := base

	if override.RepoPathOrURL != "" {
		out.RepoPathOrURL = override.RepoPathOrURL
	}
	if override.TestCommand != "" {
		out.TestCommand = override.TestCommand
	}
	if override.BenchCommand != "" {
		out.BenchCommand = override.BenchCommand
	}
	if override.Goal != "" {
		out.Goal = override.Goal
	}
	if override.MaxIterations > 0 {
		out.MaxIterations = override.MaxIterations
	}

	return out
}
