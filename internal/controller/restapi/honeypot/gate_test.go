package honeypot_test

import (
	"context"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/corazawaf/coraza/v3"
	"github.com/skudra-go/ant/migrate"

	gate "github.com/m7medvision/falsefloor/internal/controller/restapi/honeypot"
	"github.com/m7medvision/falsefloor/internal/controller/restapi/v1/staff"
	entitysighting "github.com/m7medvision/falsefloor/internal/entity/sighting"
	"github.com/m7medvision/falsefloor/internal/repo/sighting"
	staffstore "github.com/m7medvision/falsefloor/internal/repo/staff/store"
	staffseed "github.com/m7medvision/falsefloor/internal/seed/staff"
	record "github.com/m7medvision/falsefloor/internal/usecase/sighting/command"
	staffcommand "github.com/m7medvision/falsefloor/internal/usecase/staff/command"
	staffquery "github.com/m7medvision/falsefloor/internal/usecase/staff/query"
)

func TestMatchedRequestReachesStaff(t *testing.T) {
	handler, fort, log := newHandler(t, productionWAF(t))
	rec := call(handler, http.MethodGet, "/staff", "", map[string]string{"X-Probe": "match"})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !hasRule(log.Items(), 1001) {
		t.Fatalf("%+v", log.Items())
	}
	rec = call(handler, http.MethodPost, "/staff", `{"name":"Nia Probe","role":"Guide","note":"Lobby"}`, map[string]string{"X-Probe": "match"})
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "Nia Probe") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	people, err := fort.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, person := range people {
		if person.Name == "Nia Probe" {
			return
		}
	}
	t.Fatal("missing Nia Probe")
}

func TestCRSVersion(t *testing.T) {
	if gate.Version() != "v4.31.0" {
		t.Fatal(gate.Version())
	}
	if productionWAF(t) == nil {
		t.Fatal("waf")
	}
}

func TestStaffDoesNotImportCoraza(t *testing.T) {
	root := moduleRoot(t)
	for _, dir := range []string{
		"internal/entity/staff",
		"internal/entity/staff/command",
		"internal/entity/staff/query",
		"internal/usecase/staff/command",
		"internal/usecase/staff/query",
	} {
		if importsAny(t, filepath.Join(root, dir), "corazawaf") {
			t.Fatalf("%s imports coraza", dir)
		}
	}
	if !importsAny(t, filepath.Join(root, "internal/controller/restapi/honeypot"), "corazawaf") {
		t.Fatal("gate does not import coraza")
	}
}

func TestWrappedMedian(t *testing.T) {
	handler, _, _ := newHandler(t, productionWAF(t))
	var samples []time.Duration
	for run := 0; run < 3; run++ {
		call(handler, http.MethodGet, "/staff", "", nil)
		start := time.Now()
		for i := 0; i < 100; i++ {
			call(handler, http.MethodGet, "/staff", "", nil)
		}
		samples = append(samples, time.Since(start))
	}
	ordered := append([]time.Duration(nil), samples...)
	for i := 0; i < len(ordered); i++ {
		for j := i + 1; j < len(ordered); j++ {
			if ordered[j] < ordered[i] {
				ordered[i], ordered[j] = ordered[j], ordered[i]
			}
		}
	}
	t.Logf("durations %s %s %s median %s spread %s", samples[0], samples[1], samples[2], ordered[1], ordered[2]-ordered[0])
}

func newHandler(t *testing.T, waf coraza.WAF) (http.Handler, *staffstore.DB, *sighting.Log) {
	t.Helper()
	ctx := context.Background()
	root := moduleRoot(t)
	dir := t.TempDir()
	fort, err := staffstore.Open(ctx, filepath.Join(dir, "fort.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fort.DB().Close() })
	if err := migrate.Up(ctx, fort, migrate.Config{Dir: filepath.Join(root, "migrations")}); err != nil {
		t.Fatal(err)
	}
	if err := staffseed.Ensure(ctx, fort); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	staff.Mount(mux, staffcommand.Commands{Repo: fort}, staffquery.Queries{Repo: fort})
	log := sighting.NewLog(nil)
	handler := &gate.Gate{
		Next: mux,
		WAF:  waf,
		Log:  record.Command{Log: log},
	}
	return handler, fort, log
}

func productionWAF(t *testing.T) coraza.WAF {
	t.Helper()
	waf, err := gate.Load(filepath.Join(moduleRoot(t), "config", "coraza.conf"))
	if err != nil {
		t.Fatal(err)
	}
	return waf
}

func call(handler http.Handler, method, path, body string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range header {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func hasRule(items []entitysighting.Sighting, id int) bool {
	for _, item := range items {
		if item.RuleID == id {
			return true
		}
	}
	return false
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

func importsAny(t *testing.T, dir string, parts ...string) bool {
	t.Helper()
	set := token.NewFileSet()
	pkgs, err := parser.ParseDir(set, dir, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				for _, part := range parts {
					if strings.Contains(path, part) {
						return true
					}
				}
			}
		}
	}
	return false
}
