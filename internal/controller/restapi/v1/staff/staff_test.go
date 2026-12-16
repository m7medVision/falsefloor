package staff_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/m7medvision/falsefloor/internal/controller/restapi/resttest"
)

func TestOpenAPIListsStaff(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))
	rec := resttest.Do(t.Context(), router, http.MethodGet, "/openapi.json", "")
	body := rec.Body.String()

	if rec.Code != http.StatusOK || !strings.Contains(body, "/staff") || strings.Contains(body, "/login") {
		t.Fatalf("%d %s", rec.Code, body)
	}
}

func TestGetAdaAndMissing(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))

	rec := resttest.Do(t.Context(), router, http.MethodGet, "/staff/1", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ada North") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	rec = resttest.Do(t.Context(), router, http.MethodGet, "/staff/9", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "No such person.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestCreateNia(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))
	rec := resttest.Do(t.Context(), router, http.MethodPost, "/staff", `{"name":"Nia South","role":"Guide","note":"Lobby"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "Nia South") || !strings.Contains(rec.Body.String(), "probation") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestConfirmAdaOnce(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))
	rec := resttest.Do(t.Context(), router, http.MethodPost, "/staff/1/confirm", `{"version":1}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "active") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	var body struct {
		Version int64 `json:"version"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	rec = resttest.Do(t.Context(), router, http.MethodPost, "/staff/1/confirm",
		`{"version":`+versionText(body.Version)+`}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Confirm is only for someone on probation.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestPatchCyStaysAuditor(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))

	person := resttest.Do(t.Context(), router, http.MethodGet, "/staff/3", "")

	var body struct {
		Version int64 `json:"version"`
	}

	if err := json.Unmarshal(person.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	rec := resttest.Do(t.Context(), router, http.MethodPatch, "/staff/3",
		`{"role":"Changed","note":"Changed","version":`+versionText(body.Version)+`}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "This person has left. The record is closed.") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}

	rec = resttest.Do(t.Context(), router, http.MethodGet, "/staff/3", "")
	if !strings.Contains(rec.Body.String(), "Auditor") {
		t.Fatalf("%s", rec.Body.String())
	}
}

func TestSearchKeeper(t *testing.T) {
	t.Parallel()

	router := newRouter(newFakeStaff(t))
	rec := resttest.Do(t.Context(), router, http.MethodGet, "/staff?q=Keeper", "")
	body := rec.Body.String()

	if !strings.Contains(body, "Ben West") || strings.Contains(body, "Ada North") {
		t.Fatalf("%s", body)
	}
}

func versionText(n int64) string {
	b, _ := json.Marshal(n)

	return string(b)
}
