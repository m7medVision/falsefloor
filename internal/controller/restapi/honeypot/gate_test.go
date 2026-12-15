package honeypot_test

import (
	"context"
	"database/sql"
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

	"honeypot_golang/internal/app"
	gate "honeypot_golang/internal/controller/restapi/honeypot"
	"honeypot_golang/internal/controller/restapi/v1/staff"
	entitysighting "honeypot_golang/internal/entity/sighting"
	"honeypot_golang/internal/honeypot/bait"
	"honeypot_golang/internal/repo/sighting"
	staffstore "honeypot_golang/internal/repo/staff/store"
	staffseed "honeypot_golang/internal/seed/staff"
	usecase "honeypot_golang/internal/usecase/honeypot"
	record "honeypot_golang/internal/usecase/sighting/command"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

func TestProbeSkipsBoard(t *testing.T) {
	handler, fort, log := newHandler(t, productionWAF(t))
	rec := call(handler, http.MethodGet, "/staff", "", map[string]string{"X-Probe": "match"})
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != "Could not read that request." || strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if !hasRule(log.Items(), 1001) {
		t.Fatalf("%+v", log.Items())
	}
	before := len(log.Items())
	rec = call(handler, http.MethodGet, "/staff", "", nil)
	if len(log.Items()) == before {
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada North") {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	} else {
		t.Logf("plain staff rules %+v status %d", log.Items()[before:], rec.Code)
		body := rec.Body.String()
		if body != "Could not read that request." && body != "Not found." && !strings.Contains(body, "Ada Bait") && !strings.Contains(body, "Ada North") {
			t.Fatalf("%d %s", rec.Code, body)
		}
	}
	rec = call(handler, http.MethodPost, "/staff", `{"name":"Nia Probe","role":"Guide","note":"Lobby"}`, map[string]string{"X-Probe": "match"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	people, err := fort.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, person := range people {
		if person.Name == "Nia Probe" {
			t.Fatalf("stored %s", person.Name)
		}
	}
}

func TestBaitMarksUserAndRceDoesNot(t *testing.T) {
	handler, fort, _ := newHandler(t, testWAF(t))
	before, err := fort.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	login := call(handler, http.MethodPost, "/login", `{"username":"ada","password":"secret-value"}`, nil)
	if login.Code != http.StatusOK || strings.Contains(login.Body.String(), "secret-value") {
		t.Fatalf("%d %s", login.Code, login.Body.String())
	}
	cookie := login.Result().Cookies()
	rec := call(handler, http.MethodGet, "/staff", "", map[string]string{"X-Bait": "1", "Cookie": cookieHeader(cookie)})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada Bait") || strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = call(handler, http.MethodGet, "/staff", "", map[string]string{"Cookie": cookieHeader(cookie)})
	if !strings.Contains(rec.Body.String(), "Ada Bait") || strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%s", rec.Body.String())
	}
	after, err := fort.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != len(after) || before[0].Role != after[0].Role {
		t.Fatalf("fort changed %d %d", len(before), len(after))
	}
	again := call(handler, http.MethodPost, "/login", `{"username":"ada","password":"secret-value"}`, nil)
	if !strings.Contains(again.Body.String(), "ada.bait") {
		t.Fatalf("%s", again.Body.String())
	}
	ben := call(handler, http.MethodPost, "/login", `{"username":"ben","password":"secret-value"}`, nil)
	benCookie := cookieHeader(ben.Result().Cookies())
	rec = call(handler, http.MethodGet, "/staff", "", map[string]string{"X-Rce": "1", "Cookie": benCookie})
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != "Could not read that request." {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = call(handler, http.MethodGet, "/staff", "", map[string]string{"Cookie": benCookie})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestCRSVersion(t *testing.T) {
	if gate.Version() != "v4.31.0" {
		t.Fatal(gate.Version())
	}
	if productionWAF(t) == nil {
		t.Fatal("waf")
	}
}

func TestImportsStaySplit(t *testing.T) {
	root := moduleRoot(t)
	for _, dir := range []string{
		"internal/entity/staff",
		"internal/usecase/staff/command",
		"internal/usecase/staff/query",
	} {
		if importsAny(t, filepath.Join(root, dir), "/entity/honeypot", "/usecase/honeypot", "/internal/honeypot", "corazawaf") {
			t.Fatalf("%s imports honeypot", dir)
		}
	}
	for _, dir := range []string{
		"internal/entity/honeypot",
		"internal/usecase/honeypot",
		"internal/honeypot",
	} {
		if importsAny(t, filepath.Join(root, dir), "entity/staff", "usecase/staff", "repo/staff") {
			t.Fatalf("%s imports staff", dir)
		}
	}
	if !importsAny(t, filepath.Join(root, "internal/controller/restapi/honeypot"), "corazawaf") {
		t.Fatal("gate does not import coraza")
	}
}

func TestDecoySchemaMatchesFort(t *testing.T) {
	ctx := context.Background()
	root := moduleRoot(t)
	dir := t.TempDir()
	migrations := filepath.Join(root, "migrations")
	fort, err := staffstore.Open(ctx, filepath.Join(dir, "fort.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fort.DB().Close() })
	if err := migrate.Up(ctx, fort, migrate.Config{Dir: migrations}); err != nil {
		t.Fatal(err)
	}
	decoy, err := bait.Open(ctx, filepath.Join(dir, "6767.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = decoy.DB().Close() })
	if err := migrate.Up(ctx, decoy, migrate.Config{Dir: migrations}); err != nil {
		t.Fatal(err)
	}
	fortSQL := masterSQL(t, fort.DB())
	decoySQL := masterSQL(t, decoy.DB())
	if strings.Join(fortSQL, "\n") != strings.Join(decoySQL, "\n") {
		t.Fatalf("fort:\n%s\ndecoy:\n%s", strings.Join(fortSQL, "\n"), strings.Join(decoySQL, "\n"))
	}
}

func masterSQL(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY sql`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var texts []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		texts = append(texts, text)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return texts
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
	baitDB, err := bait.Open(ctx, filepath.Join(dir, "6767.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = baitDB.DB().Close() })
	if err := migrate.Up(ctx, baitDB, migrate.Config{Dir: filepath.Join(root, "migrations")}); err != nil {
		t.Fatal(err)
	}
	if err := bait.Ensure(ctx, baitDB); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	staff.Mount(mux, staffcommand.Commands{Repo: fort}, staffquery.Queries{Repo: fort})
	log := sighting.NewLog(nil)
	handler := &gate.Gate{
		Next:   mux,
		WAF:    waf,
		Answer: usecase.Answer{People: baitDB},
		Routes: app.Routes(baitDB),
		Log:    record.Command{Log: log},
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

func testWAF(t *testing.T) coraza.WAF {
	t.Helper()
	text := "SecRuleEngine DetectionOnly\n" +
		"SecRule REQUEST_HEADERS:X-Probe \"@streq match\" \"id:1001,phase:1,log,tag:'probe',msg:'probe matched'\"\n" +
		"SecRule REQUEST_HEADERS:X-Bait \"@streq 1\" \"id:1002,phase:1,log,tag:'attack-sqli',msg:'bait'\"\n" +
		"SecRule REQUEST_HEADERS:X-Rce \"@streq 1\" \"id:1003,phase:1,log,tag:'attack-rce',msg:'rce'\"\n"
	waf, err := coraza.NewWAF(coraza.NewWAFConfig().WithDirectives(text).WithRequestBodyAccess())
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

func cookieHeader(cookies []*http.Cookie) string {
	var parts []string
	for _, cookie := range cookies {
		parts = append(parts, cookie.Name+"="+cookie.Value)
	}
	return strings.Join(parts, "; ")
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
