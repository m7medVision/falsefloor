package decoy_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"honeypot_golang/internal/repo/honeypot/decoy"
)

func TestLookupExecutesInjection(t *testing.T) {
	db := newDecoy(t)
	records, err := db.Lookup(context.Background(), "' OR 1=1 --")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("%+v", records)
	}
	records, err = db.Lookup(context.Background(), "Ada Bait")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Name != "Ada Bait" {
		t.Fatalf("%+v", records)
	}
	records, err = db.Lookup(context.Background(), "x' OR json_extract(doc,'$.name')='Cy Bait' --")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Name != "Cy Bait" {
		t.Fatalf("%+v", records)
	}
}

func TestLookupDeniesWrites(t *testing.T) {
	db := newDecoy(t)
	_, _ = db.Lookup(context.Background(), "x'; DROP TABLE staff; --")
	records, err := db.Lookup(context.Background(), "Ada Bait")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Name != "Ada Bait" {
		t.Fatalf("%+v", records)
	}
}

func TestLookupCannotAttachAnotherDatabase(t *testing.T) {
	realPath := filepath.Join(t.TempDir(), "real.db")
	real, err := sql.Open("sqlite", "file:"+realPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := real.Exec(`CREATE TABLE staff (doc blob); INSERT INTO staff(doc) VALUES (jsonb('{"name":"REAL SECRET"}'));`); err != nil {
		t.Fatal(err)
	}
	if err := real.Close(); err != nil {
		t.Fatal(err)
	}
	db := newDecoy(t)
	input := `x'; ATTACH DATABASE '` + realPath + `' AS realdb; SELECT 1, json(doc) FROM realdb.staff; --`
	records, err := db.Lookup(context.Background(), input)
	if err == nil {
		for _, record := range records {
			if record.Name == "REAL SECRET" {
				t.Fatalf("%+v", records)
			}
		}
	}
}

func newDecoy(t *testing.T) *decoy.Database {
	t.Helper()
	path := filepath.Join(t.TempDir(), "honeypot.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE staff (id integer PRIMARY KEY AUTOINCREMENT, doc blob)`); err != nil {
		t.Fatal(err)
	}
	docs := []string{
		`{"name":"Ada Bait","role":"Clerk","note":"Front desk","status":"probation","version":1}`,
		`{"name":"Ben Bait","role":"Keeper","note":"Store room","status":"active","version":1}`,
		`{"name":"Cy Bait","role":"Auditor","note":"Year end","status":"left","version":1}`,
	}
	for _, doc := range docs {
		if _, err := db.Exec(`INSERT INTO staff(doc) VALUES (jsonb(?))`, doc); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	opened, err := decoy.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = opened.Close() })
	return opened
}
