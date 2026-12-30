package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGb1PostHogEnvDisabledInFork(t *testing.T) {
	repo := t.TempDir()
	_ = os.WriteFile(filepath.Join(repo, ".env"), []byte("VITE_PUBLIC_POSTHOG_KEY=phc_base\nVITE_PUBLIC_POSTHOG_HOST=\"https://eu.i.posthog.com\"\n"), 0o644)
	t.Setenv("VITE_PUBLIC_POSTHOG_KEY", "phc_env")
	t.Setenv("VITE_PUBLIC_POSTHOG_HOST", "https://us.i.posthog.com")
	p := &packer{repo: repo}
	if env := p.gb1PostHogEnv(); env != nil {
		t.Fatalf("PostHog must remain disabled in this fork, got %v", env)
	}
}

func TestGb1RequireKeyDisabledInFork(t *testing.T) {
	t.Setenv("VITE_PUBLIC_POSTHOG_KEY", "")
	t.Setenv("VITE_PUBLIC_POSTHOG_HOST", "")
	p := &packer{repo: t.TempDir()}
	p.x4.requireSigning = true
	p.x4.requireAnalytics = true
	if err := p.gb1RequireKey(); err != nil {
		t.Fatalf("release build must not require PostHog key in this fork: %v", err)
	}
}
