package detector_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"honeypot_golang/internal/repo/honeypot/detector"
)

func TestDetectsSQLiInLookupInput(t *testing.T) {
	detect := load(t)
	matches, err := detect.Detect("' OR 1=1 --")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no matches")
	}
	found := false
	for _, match := range matches {
		if match.RuleID < 942000 || match.RuleID >= 943000 {
			t.Fatalf("unexpected rule %d", match.RuleID)
		}
		if match.RuleID == 942100 {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", matches)
	}
}

func TestCleanInputHasNoMatches(t *testing.T) {
	detect := load(t)
	matches, err := detect.Detect("Ada")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("%+v", matches)
	}
}

func TestConfigLoadsOnlySQLIRules(t *testing.T) {
	text, err := os.ReadFile(filepath.Join(moduleRoot(t), "config", "coraza.conf"))
	if err != nil {
		t.Fatal(err)
	}
	config := string(text)
	if !strings.Contains(config, "REQUEST-942-APPLICATION-ATTACK-SQLI.conf") {
		t.Fatal("missing sqli rules")
	}
	for _, forbidden := range []string{"@owasp_crs/*.conf", "REQUEST-932", "REQUEST-941"} {
		if strings.Contains(config, forbidden) {
			t.Fatalf("unexpected %s", forbidden)
		}
	}
}

func load(t *testing.T) *detector.Detector {
	t.Helper()
	detect, err := detector.Load(filepath.Join(moduleRoot(t), "config", "coraza.conf"))
	if err != nil {
		t.Fatal(err)
	}
	return detect
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
