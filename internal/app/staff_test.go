package app

import (
	"context"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skudra-go/ant/migrate"

	"honeypot_golang/internal/controller/restapi/v1/staff"
	entitysighting "honeypot_golang/internal/entity/sighting"
	"honeypot_golang/internal/repo/honeypot/decoy"
	detectorpkg "honeypot_golang/internal/repo/honeypot/detector"
	"honeypot_golang/internal/repo/sighting"
	staffstore "honeypot_golang/internal/repo/staff/store"
	seed "honeypot_golang/internal/seed/staff"
	honeypotcommand "honeypot_golang/internal/usecase/honeypot/command"
	honeypotquery "honeypot_golang/internal/usecase/honeypot/query"
	record "honeypot_golang/internal/usecase/sighting/command"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

func TestCleanLookupReadsRealDatabase(t *testing.T) {
	mux, _, log := newLookupMux(t)
	rec := get(mux, "/staff?q=Keeper")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ben West") || strings.Contains(rec.Body.String(), "Bait") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if len(log.Items()) != 0 {
		t.Fatalf("%+v", log.Items())
	}
}

func TestSQLLookupAnswersFromHoneypotDatabase(t *testing.T) {
	mux, real, log := newLookupMux(t)
	rec := get(mux, "/staff?q="+url.QueryEscape("' OR 1=1 --"))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	for _, want := range []string{"Ada Bait", "Ben Bait", "Cy Bait"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, rec.Body.String())
		}
	}
	if strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%s", rec.Body.String())
	}
	if !hasRule(log.Items(), 942100) {
		t.Fatalf("%+v", log.Items())
	}
	people, err := real.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 3 || people[0].Name != "Ada North" {
		t.Fatalf("%+v", people)
	}
	clean := get(mux, "/staff?q=Keeper")
	if clean.Code != http.StatusOK || !strings.Contains(clean.Body.String(), "Ben West") || strings.Contains(clean.Body.String(), "Bait") {
		t.Fatalf("%d %s", clean.Code, clean.Body.String())
	}
	person := get(mux, "/staff/1")
	if person.Code != http.StatusOK || !strings.Contains(person.Body.String(), "Ada North") {
		t.Fatalf("%d %s", person.Code, person.Body.String())
	}
}

func TestSQLInjectionConditionIsExecutedOnHoneypotDatabase(t *testing.T) {
	mux, _, _ := newLookupMux(t)
	payload := "x' OR id=3 --"
	rec := get(mux, "/staff?q="+url.QueryEscape(payload))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Cy Bait") || strings.Contains(rec.Body.String(), "Ada Bait") {
		t.Fatalf("%s", rec.Body.String())
	}
}

func TestDomainsStaySeparate(t *testing.T) {
	root := moduleRoot(t)
	staffDirs := []string{
		"internal/entity/staff",
		"internal/repo/staff",
		"internal/usecase/staff/command",
		"internal/usecase/staff/query",
		"internal/controller/restapi/v1/staff",
	}
	for _, dir := range staffDirs {
		if importsAny(t, filepath.Join(root, dir), "internal/entity/honeypot", "internal/repo/honeypot", "internal/usecase/honeypot", "corazawaf") {
			t.Fatalf("%s imports honeypot or coraza", dir)
		}
	}
	honeypotDirs := []string{
		"internal/entity/honeypot",
		"internal/repo/honeypot",
		"internal/repo/honeypot/decoy",
		"internal/repo/honeypot/detector",
		"internal/usecase/honeypot/command",
		"internal/usecase/honeypot/query",
	}
	for _, dir := range honeypotDirs {
		if importsAny(t, filepath.Join(root, dir), "internal/entity/staff", "internal/repo/staff", "internal/usecase/staff") {
			t.Fatalf("%s imports staff", dir)
		}
	}
	if !importsAny(t, filepath.Join(root, "internal/repo/honeypot/detector"), "corazawaf") {
		t.Fatal("detector does not import coraza")
	}
}

func newLookupMux(t *testing.T) (*http.ServeMux, *staffstore.DB, *sighting.Log) {
	t.Helper()
	ctx := context.Background()
	root := moduleRoot(t)
	dir := t.TempDir()
	real, err := staffstore.Open(ctx, filepath.Join(dir, "fort.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = real.DB().Close() })
	if err := migrate.Up(ctx, real, migrate.Config{Dir: filepath.Join(root, "migrations")}); err != nil {
		t.Fatal(err)
	}
	if err := seed.Ensure(ctx, real); err != nil {
		t.Fatal(err)
	}
	honeypotPath := filepath.Join(dir, "honeypot.db")
	bait, err := staffstore.Open(ctx, honeypotPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Up(ctx, bait, migrate.Config{Dir: filepath.Join(root, "migrations")}); err != nil {
		t.Fatal(err)
	}
	if err := seed.EnsureHoneypot(ctx, bait); err != nil {
		t.Fatal(err)
	}
	if err := bait.DB().Close(); err != nil {
		t.Fatal(err)
	}
	decoyDB, err := decoy.Open(ctx, honeypotPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = decoyDB.Close() })
	detect, err := detectorpkg.Load(filepath.Join(root, "config", "coraza.conf"))
	if err != nil {
		t.Fatal(err)
	}
	log := sighting.NewLog(nil)
	lookup := lookupQueries{
		real:     real,
		honeypot: honeypotquery.Queries{Detector: detect, Decoy: decoyDB},
		record:   honeypotcommand.Command{Sightings: record.Command{Log: log}},
	}
	mux := http.NewServeMux()
	staff.Mount(mux, staffcommand.Commands{Repo: real}, staffquery.Queries{Repo: lookup})
	return mux, real, log
}

func get(mux *http.ServeMux, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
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
