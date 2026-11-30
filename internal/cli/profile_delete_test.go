package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getlago/lago-cli/internal/apperr"
	"github.com/getlago/lago-cli/internal/config"
)

// writeProfiles saves a config holding the named profiles ("name" or "name:mode",
// test mode by default), with current as the current profile, and points
// LAGO_CONFIG_FILE at it.
func writeProfiles(t *testing.T, current string, names ...string) string {
	t.Helper()
	setCleanEnvironment(t)
	path := filepath.Join(t.TempDir(), "config.toml")
	t.Setenv("LAGO_CONFIG_FILE", path)
	cfg := config.NewFile()
	cfg.CurrentProfile = current
	for _, spec := range names {
		name, mode, found := strings.Cut(spec, ":")
		if !found {
			mode = config.ModeTest
		}
		cfg.Profiles[name] = config.Profile{Region: config.RegionSelf, APIURL: "https://lago.example.test", APIKey: "lago_test_FAKE000000000000000000000000", Mode: mode}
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
	if !strings.Contains(stderr, "no configured profile is active now") {
		t.Errorf("stderr does not warn about the active profile:\n%s", stderr)
	}
}

// Review on #48: with current_profile cleared, resolution falls back to "default". When
// a live default profile exists it becomes active, and that must be named, not hidden
// behind "no profile is current".
func TestProfileDeleteCurrentProfileNamesDefaultFallback(t *testing.T) {
	path := writeProfiles(t, "staging", "staging", "default:live")

	_, stderr, err := execute(t, "", "profile", "delete", "staging", "--confirm", "staging")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if got := loadConfig(t, path).CurrentProfile; got != "" {
		t.Errorf("current_profile = %q, want empty", got)
	}
	if !strings.Contains(stderr, `[LIVE] "staging" was the active profile; commands now use profile "default" (mode: live)`) {
		t.Errorf("stderr does not name the live fallback:\n%s", stderr)
	}
	if strings.Contains(stderr, "no configured profile is active") {
		t.Errorf("stderr claims no profile is active while default is:\n%s", stderr)
	}
}

// Review on #48: a profile can be active without being current_profile, through
// LAGO_PROFILE, --profile or the implicit "default". Deleting it warns too.
func TestProfileDeleteWarnsForProfileActiveOutsideCurrentProfile(t *testing.T) {
	cases := []struct {
		name, env, wantStderr string
		argv                  []string
	}{
		{"LAGO_PROFILE", "b", "LAGO_PROFILE still names it", []string{"profile", "delete", "b", "--confirm", "b"}},
		{"--profile", "", `commands now use profile "a" (mode: test)`, []string{"--profile", "b", "profile", "delete", "b", "--confirm", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writeProfiles(t, "a", "a", "b")
			if tc.env != "" {
				t.Setenv("LAGO_PROFILE", tc.env)
			}
			_, stderr, err := execute(t, "", tc.argv...)
			if err != nil {
				t.Fatalf("delete failed: %v", err)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tc.wantStderr)
			}
		})
	}

	t.Run("implicit default", func(t *testing.T) {
		writeProfiles(t, "", "default", "other")
		_, stderr, err := execute(t, "", "profile", "delete", "default", "--confirm", "default")
		if err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		if !strings.Contains(stderr, `"default" was the active profile; no configured profile is active now`) {
			t.Errorf("stderr = %q", stderr)
		}
	})
}

func TestProfileDeleteOfInactiveProfileIsQuiet(t *testing.T) {
	writeProfiles(t, "a", "a", "b")
	_, stderr, err := execute(t, "", "profile", "delete", "b", "--confirm", "b")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if stderr != "" {
		t.Errorf("deleting an inactive profile printed to stderr: %q", stderr)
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
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	for _, argv := range [][]string{
		{"profile", "delete", "first"},
		{"profile", "delete", "first", "--confirm", "other"},
	} {
		_, _, err := execute(t, "y\n", argv...)
		if apperr.ExitCode(err) != apperr.ExitUsage {
			t.Errorf("%v: exit code = %d, want %d (%v)", argv, apperr.ExitCode(err), apperr.ExitUsage, err)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("a refused delete rewrote the configuration:\n%s", after)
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

// Review on #48: the prompt is the shared confirmation policy keyed on the deleted
// profile's mode. A live profile's name must be typed back; y/N is enough for test.
// The interactive branch needs a terminal, so the policy is exercised here directly.
func TestProfileDeletePromptFollowsProfileMode(t *testing.T) {
	cases := []struct {
		input   string
		live    bool
		wantErr bool
	}{
		{"staging\n", true, false},
		{"y\n", true, true},
		{"\n", true, true},
		{"y\n", false, false},
		{"\n", false, true},
		{"n\n", false, true},
		{"", false, true},
	}
	for _, tc := range cases {
		var errOut bytes.Buffer
		err := promptConfirmation(strings.NewReader(tc.input), &errOut, "staging", tc.live)
		if (err != nil) != tc.wantErr {
			t.Errorf("live=%v input %q: err = %v, wantErr %v", tc.live, tc.input, err, tc.wantErr)
		}
	}
}
