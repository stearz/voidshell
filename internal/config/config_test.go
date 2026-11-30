package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load(\"\") error: %v", err)
	}
	if cfg.Workspace.IdleTimeout != "0s" {
		t.Fatalf("default idle timeout = %q", cfg.Workspace.IdleTimeout)
	}
	if cfg.Workspace.RuntimeClassName != "" {
		t.Errorf("default runtime class = %q, want empty", cfg.Workspace.RuntimeClassName)
	}
	if cfg.SSH.Port != 2222 {
		t.Errorf("default SSH port: got %d, want 2222", cfg.SSH.Port)
	}
	if cfg.Auth.KeyCacheTTL != "5m" {
		t.Errorf("default key cache TTL: got %q, want \"5m\"", cfg.Auth.KeyCacheTTL)
	}
	if cfg.Kubernetes.GuestNamespace != "voidshell-workspaces" {
		t.Errorf("default guest namespace: got %q, want %q", cfg.Kubernetes.GuestNamespace, "voidshell-workspaces")
	}
	if cfg.Kubernetes.StorageClass != "" {
		t.Errorf("default storage class: got %q, want empty to use cluster default", cfg.Kubernetes.StorageClass)
	}
	if cfg.Kubernetes.StorageSize != "5Gi" {
		t.Errorf("default storage size: got %q, want %q", cfg.Kubernetes.StorageSize, "5Gi")
	}
	if cfg.Workspace.Image != "ghcr.io/stearz/voidshell-workspace:main" {
		t.Errorf("default workspace image: got %q, want %q", cfg.Workspace.Image, "ghcr.io/stearz/voidshell-workspace:main")
	}
	if len(cfg.Workspace.ShellCommand) != 2 || cfg.Workspace.ShellCommand[0] != "/bin/bash" || cfg.Workspace.ShellCommand[1] != "-l" {
		t.Errorf("default shell command: got %v, want [/bin/bash -l]", cfg.Workspace.ShellCommand)
	}
}

func TestLoadFromFile(t *testing.T) {
	content := `
ssh:
  port: 2200
  hostKeyPath: /etc/voidshell/host_key
auth:
  allowedGitHubUsers:
    - alice
    - bob
kubernetes:
  guestNamespace: shells
  storageClass: fast-ssd
  storageSize: 10Gi
workspace:
  image: debian:12
  runtimeClassName: kata-clh
  shellCommand:
    - /bin/sh
    - -l
`
	path := filepath.Join(t.TempDir(), "voidshell.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) error: %v", path, err)
	}

	if cfg.SSH.Port != 2200 {
		t.Errorf("SSH port: got %d, want 2200", cfg.SSH.Port)
	}
	if cfg.SSH.HostKeyPath != "/etc/voidshell/host_key" {
		t.Errorf("host key path: got %q", cfg.SSH.HostKeyPath)
	}
	if len(cfg.Auth.AllowedGitHubUsers) != 2 || cfg.Auth.AllowedGitHubUsers[0] != "alice" {
		t.Errorf("allowed users: got %v", cfg.Auth.AllowedGitHubUsers)
	}
	if cfg.Kubernetes.GuestNamespace != "shells" {
		t.Errorf("guest namespace: got %q", cfg.Kubernetes.GuestNamespace)
	}
	if cfg.Kubernetes.StorageClass != "fast-ssd" {
		t.Errorf("storage class: got %q", cfg.Kubernetes.StorageClass)
	}
	if cfg.Kubernetes.StorageSize != "10Gi" {
		t.Errorf("storage size: got %q", cfg.Kubernetes.StorageSize)
	}
	if cfg.Workspace.Image != "debian:12" {
		t.Errorf("workspace image: got %q", cfg.Workspace.Image)
	}
	if cfg.Workspace.RuntimeClassName != "kata-clh" {
		t.Errorf("workspace runtime class = %q, want kata-clh", cfg.Workspace.RuntimeClassName)
	}
	if len(cfg.Workspace.ShellCommand) != 2 {
		t.Errorf("shell command: got %v", cfg.Workspace.ShellCommand)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	t.Setenv("VOIDSHELL_SSH_PORT", "2300")
	t.Setenv("VOIDSHELL_K8S_GUEST_NAMESPACE", "env-ns")
	t.Setenv("VOIDSHELL_AUTH_ALLOWED_USERS", "carol, dave")
	t.Setenv("VOIDSHELL_AUTH_KEY_CACHE_TTL", "10m")
	t.Setenv("VOIDSHELL_WORKSPACE_IMAGE", "alpine:3.19")
	t.Setenv("VOIDSHELL_WORKSPACE_RUNTIME_CLASS_NAME", "kata-qemu")
	t.Setenv("VOIDSHELL_WORKSPACE_SHELL_COMMAND", "/bin/sh,-l")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if cfg.SSH.Port != 2300 {
		t.Errorf("SSH port from env: got %d, want 2300", cfg.SSH.Port)
	}
	if cfg.Kubernetes.GuestNamespace != "env-ns" {
		t.Errorf("guest namespace from env: got %q", cfg.Kubernetes.GuestNamespace)
	}
	if len(cfg.Auth.AllowedGitHubUsers) != 2 || cfg.Auth.AllowedGitHubUsers[1] != "dave" {
		t.Errorf("allowed users from env: got %v", cfg.Auth.AllowedGitHubUsers)
	}
	if cfg.Auth.KeyCacheTTL != "10m" {
		t.Errorf("key cache TTL from env: got %q, want \"10m\"", cfg.Auth.KeyCacheTTL)
	}
	if cfg.Workspace.Image != "alpine:3.19" {
		t.Errorf("workspace image from env: got %q", cfg.Workspace.Image)
	}
	if cfg.Workspace.RuntimeClassName != "kata-qemu" {
		t.Errorf("workspace runtime class from env = %q, want kata-qemu", cfg.Workspace.RuntimeClassName)
	}
	if len(cfg.Workspace.ShellCommand) != 2 || cfg.Workspace.ShellCommand[0] != "/bin/sh" {
		t.Errorf("shell command from env: got %v", cfg.Workspace.ShellCommand)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/voidshell.yaml")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestWorkspaceBackend(t *testing.T) {
	for _, backend := range []string{"kubernetes", "ssh", "unknown"} {
		t.Run(backend, func(t *testing.T) {
			t.Setenv("VOIDSHELL_WORKSPACE_BACKEND", backend)
			cfg, err := Load("")
			if backend == "unknown" {
				if err == nil {
					t.Fatal("unknown backend accepted")
				}
				return
			}
			if err != nil || cfg.Workspace.Backend != backend {
				t.Fatalf("config=%v err=%v", cfg, err)
			}
		})
	}
}

func TestWorkspaceIdleTimeout(t *testing.T) {
	for _, value := range []string{"0s", "30m", "24h", "-1s", "invalid", "999999999999h"} {
		t.Run(value, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte("workspace:\n  idleTimeout: "+value+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			valid := value == "0s" || value == "30m" || value == "24h"
			if valid && (err != nil || cfg.Workspace.IdleTimeout != value) {
				t.Fatalf("load=%v, %v", cfg, err)
			}
			if !valid && err == nil {
				t.Fatal("accepted invalid duration")
			}
		})
	}
	t.Run("environment overrides file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("workspace:\n  idleTimeout: 24h\n"), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("VOIDSHELL_WORKSPACE_IDLE_TIMEOUT", "30m")
		cfg, err := Load(path)
		if err != nil || cfg.Workspace.IdleTimeout != "30m" {
			t.Fatalf("load=%v, %v", cfg, err)
		}
		t.Setenv("VOIDSHELL_WORKSPACE_IDLE_TIMEOUT", "-1m")
		if _, err := Load(path); err == nil {
			t.Fatal("accepted negative environment override")
		}
	})
}
