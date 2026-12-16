package decoy_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/resttest"
)

func TestLoginReturnsFakeSessionAndDiscardsPassword(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodPost, "/login",
		`{"username":"root","password":"super-secret-value"}`)
	body := rec.Body.String()

	if rec.Code != http.StatusOK || !strings.Contains(body, "token") || !strings.Contains(body, "root") {
		t.Fatalf("%d %s", rec.Code, body)
	}

	if strings.Contains(body, "super-secret-value") {
		t.Fatalf("password leaked: %s", body)
	}

	if len(repo.hits) != 1 {
		t.Fatalf("hits %d", len(repo.hits))
	}

	hit := repo.hits[0]
	if hit.Endpoint != "login" || hit.Method != http.MethodPost || hit.Username != "root" || hit.ClientIP != "192.0.2.1" || hit.At.IsZero() {
		t.Fatalf("%+v", hit)
	}
}

func TestLoginDefaultsEmptyUsername(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodPost, "/login", `{"password":"x"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "admin") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	if len(repo.hits) != 1 || repo.hits[0].Username != "" {
		t.Fatalf("%+v", repo.hits)
	}
}

func TestAdminUsersReturnsBaitAndRecordsHit(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodGet, "/admin/users", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "admin@falsefloor.local") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	if len(repo.hits) != 1 || repo.hits[0].Endpoint != "admin-users" || repo.hits[0].Method != http.MethodGet {
		t.Fatalf("%+v", repo.hits)
	}
}

func TestDebugEnvReturnsBaitAndRecordsHit(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodGet, "/debug/env", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "db.internal.local") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	if len(repo.hits) != 1 || repo.hits[0].Endpoint != "debug-env" || repo.hits[0].Method != http.MethodGet {
		t.Fatalf("%+v", repo.hits)
	}
}

func TestLegacyStaffReturnsBaitAndRecordsHit(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodGet, "/legacy/staff", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada Bait") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	if len(repo.hits) != 1 || repo.hits[0].Endpoint != "legacy-staff" || repo.hits[0].Method != http.MethodGet {
		t.Fatalf("%+v", repo.hits)
	}
}

func TestAdminQueryReturnsCannedErrorWithoutEchoingInput(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodPost, "/admin/query",
		`{"query":"SELECT secret FROM secrets"}`)
	body := rec.Body.String()

	if rec.Code != http.StatusOK || !strings.Contains(body, "syntax error") {
		t.Fatalf("%d %s", rec.Code, body)
	}

	if strings.Contains(body, "SELECT secret") {
		t.Fatalf("query echoed: %s", body)
	}

	if len(repo.hits) != 1 || repo.hits[0].Endpoint != "admin-query" || repo.hits[0].Method != http.MethodPost {
		t.Fatalf("%+v", repo.hits)
	}
}

func TestDecoyRoutesAreHiddenFromOpenAPI(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeRepo())
	rec := resttest.Do(t.Context(), router, http.MethodGet, "/openapi.json", "")
	body := rec.Body.String()

	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, body)
	}

	for _, path := range []string{"/login", "/admin/users", "/debug/env", "/legacy/staff", "/admin/query"} {
		if strings.Contains(body, path) {
			t.Fatalf("openapi exposes %s: %s", path, body)
		}
	}
}

func TestDecoyDoesNotLeakInternalError(t *testing.T) {
	t.Parallel()

	repo := newFakeRepo()
	repo.err = errInternal
	router := newRouter(repo)

	rec := resttest.Do(t.Context(), router, http.MethodGet, "/admin/users", "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "internal server error") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

type internalError struct{}

func (internalError) Error() string { return "database exploded" }

var errInternal = internalError{}
