package beadsmonitor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Client wraps the bd CLI for interacting with beads.
type Client struct {
	WorkDir string
}

// NewClient creates a new Client for the given working directory.
func NewClient(workDir string) *Client {
	return &Client{WorkDir: workDir}
}

// IsBdInstalled checks if the bd binary is on PATH.
func IsBdInstalled() bool {
	_, err := exec.LookPath("bd")
	return err == nil
}

// IsInitialized checks if .beads/ directory exists in the working directory.
func (c *Client) IsInitialized() bool {
	info, err := os.Stat(filepath.Join(c.WorkDir, ".beads"))
	return err == nil && info.IsDir()
}

// Init runs bd init to initialize a beads project.
func (c *Client) Init(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "bd", "init")
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd init: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// List retrieves issues from beads with optional filtering.
func (c *Client) List(ctx context.Context, f *Filter) ([]Issue, error) {
	args := []string{"list", "--json"}
	if f != nil {
		if f.Status != nil {
			args = append(args, "--status", string(*f.Status))
		}
		if f.Type != nil {
			args = append(args, "--type", string(*f.Type))
		}
		if f.Priority != nil {
			args = append(args, "--priority", fmt.Sprintf("%d", *f.Priority))
		}
		if f.Label != nil {
			args = append(args, "--label", *f.Label)
		}
		if f.Assignee != nil {
			args = append(args, "--assignee", *f.Assignee)
		}
	}
	cmd := exec.CommandContext(ctx, "bd", args...)
	cmd.Dir = c.WorkDir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("bd list: %w", err)
	}
	var issues []Issue
	if err := json.Unmarshal(out, &issues); err != nil {
		return nil, fmt.Errorf("bd list: parse: %w", err)
	}
	return issues, nil
}

// Show retrieves a single issue by ID.
func (c *Client) Show(ctx context.Context, id string) (*Issue, error) {
	cmd := exec.CommandContext(ctx, "bd", "show", id, "--json")
	cmd.Dir = c.WorkDir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("bd show %s: %w", id, err)
	}
	var issue Issue
	if err := json.Unmarshal(out, &issue); err != nil {
		return nil, fmt.Errorf("bd show %s: parse: %w", id, err)
	}
	return &issue, nil
}

// Create creates a new issue.
func (c *Client) Create(ctx context.Context, title string, opts CreateOptions) (*Issue, error) {
	args := []string{"create", title, "--json"}
	if opts.Type != "" {
		args = append(args, "--type", string(opts.Type))
	}
	if opts.Priority >= 0 {
		args = append(args, "--priority", fmt.Sprintf("%d", opts.Priority))
	}
	if opts.Assignee != "" {
		args = append(args, "--assignee", opts.Assignee)
	}
	if opts.Description != "" {
		args = append(args, "--description", opts.Description)
	}
	for _, label := range opts.Labels {
		args = append(args, "--label", label)
	}
	cmd := exec.CommandContext(ctx, "bd", args...)
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("bd create: %s: %w", strings.TrimSpace(string(out)), err)
	}
	var issue Issue
	if err := json.Unmarshal(out, &issue); err != nil {
		return nil, fmt.Errorf("bd create: parse: %w", err)
	}
	return &issue, nil
}

// Update updates an existing issue.
func (c *Client) Update(ctx context.Context, id string, opts UpdateOptions) error {
	args := []string{"update", id, "--json"}
	if opts.Title != nil {
		args = append(args, "--title", *opts.Title)
	}
	if opts.Status != nil {
		args = append(args, "--status", string(*opts.Status))
	}
	if opts.Priority != nil {
		args = append(args, "--priority", fmt.Sprintf("%d", *opts.Priority))
	}
	if opts.Assignee != nil {
		args = append(args, "--assignee", *opts.Assignee)
	}
	if opts.Type != nil {
		args = append(args, "--type", string(*opts.Type))
	}
	cmd := exec.CommandContext(ctx, "bd", args...)
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd update %s: %s: %w", id, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// Close closes an issue with a reason.
func (c *Client) Close(ctx context.Context, id string, reason string) error {
	args := []string{"close", id, "--json"}
	if reason != "" {
		args = append(args, "--reason", reason)
	}
	cmd := exec.CommandContext(ctx, "bd", args...)
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd close %s: %s: %w", id, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// Reopen reopens a closed issue.
func (c *Client) Reopen(ctx context.Context, id string, reason string) error {
	args := []string{"reopen", id, "--json"}
	if reason != "" {
		args = append(args, "--reason", reason)
	}
	cmd := exec.CommandContext(ctx, "bd", args...)
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd reopen %s: %s: %w", id, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// AddLabel adds a label to an issue.
func (c *Client) AddLabel(ctx context.Context, id, label string) error {
	cmd := exec.CommandContext(ctx, "bd", "label", "add", id, label, "--json")
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd label add: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// RemoveLabel removes a label from an issue.
func (c *Client) RemoveLabel(ctx context.Context, id, label string) error {
	cmd := exec.CommandContext(ctx, "bd", "label", "remove", id, label, "--json")
	cmd.Dir = c.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("bd label remove: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// Ready returns issues that are ready to work on.
func (c *Client) Ready(ctx context.Context) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, "bd", "ready", "--json")
	cmd.Dir = c.WorkDir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("bd ready: %w", err)
	}
	var issues []Issue
	if err := json.Unmarshal(out, &issues); err != nil {
		return nil, fmt.Errorf("bd ready: parse: %w", err)
	}
	return issues, nil
}

// Blocked returns issues that are blocked.
func (c *Client) Blocked(ctx context.Context) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, "bd", "blocked", "--json")
	cmd.Dir = c.WorkDir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("bd blocked: %w", err)
	}
	var issues []Issue
	if err := json.Unmarshal(out, &issues); err != nil {
		return nil, fmt.Errorf("bd blocked: parse: %w", err)
	}
	return issues, nil
}

// DepTree returns the dependency tree for an issue as text.
func (c *Client) DepTree(ctx context.Context, id string) (string, error) {
	cmd := exec.CommandContext(ctx, "bd", "dep", "tree", id)
	cmd.Dir = c.WorkDir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("bd dep tree %s: %w", id, err)
	}
	return string(out), nil
}
