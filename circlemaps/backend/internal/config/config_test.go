package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvironmentFileFindsBackendEnvFromWorkspaceRoot(t *testing.T) {
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	previousKey, hadPreviousKey := os.LookupEnv("GEMINI_API_KEY")
	if err := os.Unsetenv("GEMINI_API_KEY"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if hadPreviousKey {
			_ = os.Setenv("GEMINI_API_KEY", previousKey)
		} else {
			_ = os.Unsetenv("GEMINI_API_KEY")
		}
	})

	workspace := t.TempDir()
	backendDirectory := filepath.Join(workspace, "backend")
	if err := os.MkdirAll(backendDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	envFile := filepath.Join(backendDirectory, ".env")
	if err := os.WriteFile(envFile, []byte("GEMINI_API_KEY=test-key-from-backend-env\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	}()

	if err := loadEnvironmentFile(); err != nil {
		t.Fatalf("loadEnvironmentFile() error = %v", err)
	}
	if got := os.Getenv("GEMINI_API_KEY"); got != "test-key-from-backend-env" {
		t.Errorf("GEMINI_API_KEY = %q, want key loaded from backend/.env", got)
	}
}
