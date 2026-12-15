package staff_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/skudra-go/ant/migrate"

	"honeypot_golang/internal/controller/restapi/v1/staff"
	"honeypot_golang/internal/repo/staff/store"
	seed "honeypot_golang/internal/seed/staff"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

func TestOpenAPIListsStaff(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodGet, "/openapi.json", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/staff") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestGetAdaAndMissing(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodGet, "/staff/1", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, mux, http.MethodGet, "/staff/9", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "No such person.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestCreateNia(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodPost, "/staff", `{"name":"Nia South","role":"Guide","note":"Lobby"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "Nia South") || !strings.Contains(rec.Body.String(), "probation") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestConfirmAdaOnce(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodPost, "/staff/1/confirm", `{"version":1}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "active") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Version int64 `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	rec = call(t, mux, http.MethodPost, "/staff/1/confirm", `{"version":`+itoa(body.Version)+`}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Confirm is only for someone on probation.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestPatchCyStaysAuditor(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodPatch, "/staff/3", `{"role":"Changed","note":"Changed","version":1}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "This person has left. The record is closed.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = call(t, mux, http.MethodGet, "/staff/3", "")
	if !strings.Contains(rec.Body.String(), "Auditor") {
		t.Fatalf("%s", rec.Body.String())
	}
}

func TestLoginDiscardsPassword(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodPost, "/login", `{"username":"ada","password":"secret-value"}`)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "decoy") || strings.Contains(body, "secret-value") {
		t.Fatalf("%d %s", rec.Code, body)
	}
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "session=decoy") {
		t.Fatalf("cookie %s", rec.Header().Get("Set-Cookie"))
	}
}

func TestStaffListMedian(t *testing.T) {
	mux := newMux(t)
	var samples []time.Duration
	for run := 0; run < 3; run++ {
		call(t, mux, http.MethodGet, "/staff", "")
		start := time.Now()
		for i := 0; i < 100; i++ {
			rec := call(t, mux, http.MethodGet, "/staff", "")
			if rec.Code != http.StatusOK {
				t.Fatalf("%d", rec.Code)
			}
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

func TestSearchKeeper(t *testing.T) {
	mux := newMux(t)
	rec := call(t, mux, http.MethodGet, "/staff?q=Keeper", "")
	body := rec.Body.String()
	if !strings.Contains(body, "Ben West") || strings.Contains(body, "Ada North") {
		t.Fatalf("%s", body)
	}
}

func newMux(t *testing.T) *http.ServeMux {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "fort.db")
	db, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.DB().Close() })
	if err := migrate.Up(ctx, db, migrate.Config{Dir: migrationsDir(t)}); err != nil {
		t.Fatal(err)
	}
	if err := seed.Ensure(ctx, db); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	staff.Mount(mux, staffcommand.Commands{Repo: db}, staffquery.Queries{Repo: db})
	return mux
}

func call(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
