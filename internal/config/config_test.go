package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "repos.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
		want    []string
	}{
		{
			name:    "valid file",
			content: "repos:\n  - a7d-corp/github-pr-summarizer\n  - giantswarm/happa\n",
			want:    []string{"a7d-corp/github-pr-summarizer", "giantswarm/happa"},
		},
		{
			name:    "malformed yaml",
			content: "repos: [\n",
			wantErr: true,
		},
		{
			name:    "empty repos",
			content: "repos: []\n",
			wantErr: true,
		},
		{
			name:    "missing repos key",
			content: "foo: bar\n",
			wantErr: true,
		},
		{
			name:    "malformed owner/name entry",
			content: "repos:\n  - not-a-valid-entry\n",
			wantErr: true,
		},
		{
			name:    "entry with too many slashes",
			content: "repos:\n  - a/b/c\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTempConfig(t, tt.content)
			cfg, err := Load(path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if len(cfg.Repos) != len(tt.want) {
				t.Fatalf("Load() repos = %v, want %v", cfg.Repos, tt.want)
			}
			for i, r := range tt.want {
				if cfg.Repos[i] != r {
					t.Errorf("Load() repos[%d] = %q, want %q", i, cfg.Repos[i], r)
				}
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err == nil {
		t.Fatal("Load() expected error for missing file, got nil")
	}
}

func TestFromRepo(t *testing.T) {
	tests := []struct {
		name    string
		repo    string
		wantErr bool
	}{
		{name: "valid repo", repo: "a7d-corp/github-pr-summarizer"},
		{name: "missing slash", repo: "not-a-valid-entry", wantErr: true},
		{name: "too many slashes", repo: "a/b/c", wantErr: true},
		{name: "empty owner", repo: "/name", wantErr: true},
		{name: "empty name", repo: "owner/", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := FromRepo(tt.repo)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("FromRepo(%q) expected error, got nil", tt.repo)
				}
				return
			}
			if err != nil {
				t.Fatalf("FromRepo(%q) unexpected error: %v", tt.repo, err)
			}
			if len(cfg.Repos) != 1 || cfg.Repos[0] != tt.repo {
				t.Errorf("FromRepo(%q) repos = %v, want [%s]", tt.repo, cfg.Repos, tt.repo)
			}
		})
	}
}

func TestAllowlist(t *testing.T) {
	cfg := Config{Repos: []string{"a7d-corp/github-pr-summarizer", "giantswarm/happa"}}
	allow := cfg.Allowlist()

	if _, ok := allow["a7d-corp/github-pr-summarizer"]; !ok {
		t.Error("Allowlist() missing a7d-corp/github-pr-summarizer")
	}
	if _, ok := allow["giantswarm/happa"]; !ok {
		t.Error("Allowlist() missing giantswarm/happa")
	}
	if _, ok := allow["not/present"]; ok {
		t.Error("Allowlist() unexpectedly contains not/present")
	}
	if len(allow) != 2 {
		t.Errorf("Allowlist() len = %d, want 2", len(allow))
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/home/example/.config")

	path, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() unexpected error: %v", err)
	}

	want := "/home/example/.config/github-pr-summarizer/repos.yaml"
	if path != want {
		t.Errorf("DefaultPath() = %q, want %q", path, want)
	}
}

func TestParseGitHubRemote(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{name: "https with .git", url: "https://github.com/a7d-corp/github-pr-summarizer.git", want: "a7d-corp/github-pr-summarizer"},
		{name: "https without .git", url: "https://github.com/a7d-corp/github-pr-summarizer", want: "a7d-corp/github-pr-summarizer"},
		{name: "https with trailing slash", url: "https://github.com/a7d-corp/github-pr-summarizer/", want: "a7d-corp/github-pr-summarizer"},
		{name: "scp-style ssh", url: "git@github.com:a7d-corp/github-pr-summarizer.git", want: "a7d-corp/github-pr-summarizer"},
		{name: "ssh url", url: "ssh://git@github.com/a7d-corp/github-pr-summarizer.git", want: "a7d-corp/github-pr-summarizer"},
		{name: "surrounding whitespace", url: "  git@github.com:a7d-corp/github-pr-summarizer.git\n", want: "a7d-corp/github-pr-summarizer"},
		{name: "gitlab host", url: "https://gitlab.com/a7d-corp/github-pr-summarizer.git", wantErr: true},
		{name: "github lookalike host", url: "https://notgithub.com/a/b.git", wantErr: true},
		{name: "missing name", url: "https://github.com/a7d-corp", wantErr: true},
		{name: "empty", url: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseGitHubRemote(tt.url)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseGitHubRemote(%q) = %q, expected error", tt.url, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseGitHubRemote(%q) unexpected error: %v", tt.url, err)
			}
			if got != tt.want {
				t.Errorf("ParseGitHubRemote(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}
