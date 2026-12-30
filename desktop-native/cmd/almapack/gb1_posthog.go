package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// gb1AppPkg holds the PostHog key and host the app links in
// (internal/app/gb1_posthog.go).
const gb1AppPkg = "github.com/yetone/alma/desktop-native/internal/app"

// gb1RequireKey is a no-op in this fork: telemetry is permanently disabled.
func (p *packer) gb1RequireKey() error {
	return nil
}

// gb1PostHogEnv is a no-op in this fork: never link PostHog keys into builds.
func (p *packer) gb1PostHogEnv() []string {
	logf("PostHog: disabled in this fork")
	return nil
}

// gb1DotEnv reads repo/.env, .env.local, .env.production,
// .env.production.local, later files winning (Vite's loadEnv).
func gb1DotEnv(repo string) map[string]string {
	out := map[string]string{}
	if repo == "" {
		return out
	}
	for _, name := range []string{".env", ".env.local", ".env.production", ".env.production.local"} {
		f, err := os.Open(filepath.Join(repo, name))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line = strings.TrimPrefix(line, "export ")
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			v = strings.TrimSpace(v)
			if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
				v = v[1 : len(v)-1]
			} else if i := strings.Index(v, " #"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			}
			out[strings.TrimSpace(k)] = v
		}
		f.Close()
	}
	return out
}
