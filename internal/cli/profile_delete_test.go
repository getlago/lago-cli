package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getlago/lago-cli/internal/apperr"
	"github.com/getlago/lago-cli/internal/config"
)

// writeProfiles saves a config holding the named profiles, with current as the
// current profile, and points LAGO_CONFIG_FILE at it.
func writeProfiles(t *testing.T, current string, names ...string) string {
	t.Helper()
	setCleanEnvironment(t)
	path := filepath.Join(t.TempDir(), "config.toml")
	t.Setenv("LAGO_CONFIG_FILE", path)
	cfg := config.NewFile()
	cfg.CurrentProfile = current
	for _, name := range names {
		cfg.Profiles[name] = config.Profile{Region: config.RegionSelf, APIURL: "https://lago.example.test", APIKey: "lago_test_FAKE000000000000000000000000", Mode: config.ModeTest}
	}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProfileDeleteRemovesProfileWithConfirm(t *testing.T) {
	path := writeProfiles(t, "first", "first", "second")

	stdout, stderr, err := execute(t, "", "profile", "delete", "second", "--confirm", "second")
	if err != nil {
		t.Fatalf("delete failed: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, `Profile "second" deleted.`) {
		t.Errorf("stdout = %q", stdout)
	}
	cfg := loadConfig(t, path)
	if _, ok := cfg.Profiles["second"]; ok {
		t.Error("profile was not deleted")
	}
	if _, ok := cfg.Profiles["first"]; !ok {
		t.Error("an unrelated profile was deleted")
	}
	if cfg.CurrentProfile != "first" {
		t.Errorf("current_profile changed to %q", cfg.CurrentProfile)
	}
}

// Deleting the current profile must not leave current_profile naming a profile that
// no longer exists, and the operator is told nothing is current any more.
func TestProfileDeleteCurrentProfileClearsCurrent(t *testing.T) {
	path := writeProfiles(t, "first", "first", "second")

	_, stderr, err := execute(t, "", "profile", "rm", "first", "--confirm", "first")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if got := loadConfig(t, path).CurrentProfile; got != "" {
		t.Errorf("current_profile = %q, want empty", got)
	}
	if !strings.Contains(stderr, "no profile is current now") {
		t.Errorf("stderr does not warn about the current profile:\n%s", stderr)
	}
}

func TestProfileDeleteUnknownProfileIsNotFound(t *testing.T) {
	writeProfiles(t, "first", "first")

	_, _, err := execute(t, "", "profile", "delete", "missing", "--confirm", "missing")
	if apperr.ExitCode(err) != apperr.ExitNotFound {
		t.Fatalf("exit code = %d, want %d (%v)", apperr.ExitCode(err), apperr.ExitNotFound, err)
	}
}

func TestProfileDeleteRequiresConfirmationWhenNotInteractive(t *testing.T) {
	path := writeProfiles(t, "first", "first")

	for _, argv := range [][]string{
		{"profile", "delete", "first"},
		{"profile", "delete", "first", "--confirm", "other"},
	} {
		_, _, err := execute(t, "y\n", argv...)
		if apperr.ExitCode(err) != apperr.ExitUsage {
			t.Errorf("%v: exit code = %d, want %d (%v)", argv, apperr.ExitCode(err), apperr.ExitUsage, err)
		}
	}
	if _, ok := loadConfig(t, path).Profiles["first"]; !ok {
		t.Error("profile was deleted without confirmation")
	}
}

func TestProfileDeleteDryRunKeepsProfile(t *testing.T) {
	path := writeProfiles(t, "first", "first")

	stdout, _, err := execute(t, "", "--dry-run", "profile", "delete", "first")
	if err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	if !strings.Contains(stdout, `Would delete profile "first"`) {
		t.Errorf("stdout = %q", stdout)
	}
	if _, ok := loadConfig(t, path).Profiles["first"]; !ok {
		t.Error("dry run deleted the profile")
	}
}

func TestPromptProfileDeleteDefaultsToRefusing(t *testing.T) {
	for input, wantErr := range map[string]bool{"y\n": false, "YES\n": false, "\n": true, "n\n": true, "": true} {
		var errOut bytes.Buffer
		err := promptProfileDelete(strings.NewReader(input), &errOut, "staging")
		if (err != nil) != wantErr {
			t.Errorf("input %q: err = %v, wantErr %v", input, err, wantErr)
		}
		if !strings.Contains(errOut.String(), `Delete profile "staging"`) {
			t.Errorf("input %q: prompt = %q", input, errOut.String())
		}
	}
}
