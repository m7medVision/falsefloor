package bait

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/sqlite"
	_ "modernc.org/sqlite"

	repo "honeypot_golang/internal/repo/honeypot"
)

type Record struct {
	ID  int64
	Doc []byte
}

func (Record) Configure(b *ant.ModelBuilder[Record]) {
	b.Table("staff")
}

type DB struct {
	ant.Context
	Docs ant.Table[Record]
}

func DSN(path string) string {
	return "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
}

func Open(ctx context.Context, path string) (*DB, error) {
	if path == "" {
		path = filepath.Join("data", "6767.db")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := ant.Open[DB](ctx, sqlite.Dialect, DSN(path))
	if err != nil {
		return nil, err
	}
	if _, err := db.DB().ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return nil, err
	}
	return db, nil
}

type personDoc struct {
	Username  string `json:"username"`
	Attribute bool   `json:"db"`
}

func (db *DB) Get(ctx context.Context, id int64) (repo.Person, error) {
	var text string
	err := db.DB().QueryRowContext(ctx, `
		SELECT json(doc) FROM staff
		WHERE id = ? AND json_extract(doc, '$.db') IS NOT NULL`, id).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return repo.Person{}, sql.ErrNoRows
	}
	if err != nil {
		return repo.Person{}, err
	}
	var doc personDoc
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return repo.Person{}, err
	}
	return repo.Person{ID: id, Username: doc.Username, Attribute: doc.Attribute}, nil
}

func (db *DB) Open(ctx context.Context, username string) (repo.Person, error) {
	var id int64
	var text string
	err := db.DB().QueryRowContext(ctx, `
		SELECT id, json(doc) FROM staff
		WHERE json_extract(doc, '$.username') = ?
		  AND json_extract(doc, '$.db') IS NOT NULL`, username).Scan(&id, &text)
	if err == nil {
		var doc personDoc
		if err := json.Unmarshal([]byte(text), &doc); err != nil {
			return repo.Person{}, err
		}
		return repo.Person{ID: id, Username: doc.Username, Attribute: doc.Attribute}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return repo.Person{}, err
	}
	raw, err := json.Marshal(personDoc{Username: username, Attribute: true})
	if err != nil {
		return repo.Person{}, err
	}
	result, err := db.DB().ExecContext(ctx, `INSERT INTO staff(doc) VALUES (jsonb(?))`, string(raw))
	if err != nil {
		return repo.Person{}, err
	}
	id, err = result.LastInsertId()
	if err != nil {
		return repo.Person{}, err
	}
	return repo.Person{ID: id, Username: username, Attribute: true}, nil
}

func (db *DB) CloseReal(ctx context.Context, id int64) error {
	_, err := db.DB().ExecContext(ctx, `
		UPDATE staff
		SET doc = jsonb_set(doc, '$.db', json('false'))
		WHERE id = ?`, id)
	return err
}

type Accounts struct {
	DB *DB
}

func (a Accounts) Read(ctx context.Context) ([]string, error) {
	return read(ctx, a.DB, `json_extract(doc, '$.secret') IS NOT NULL`, false)
}

type Board struct {
	DB  *DB
	One bool
}

func (b Board) Read(ctx context.Context) ([]string, error) {
	return read(ctx, b.DB, `json_extract(doc, '$.status') IS NOT NULL`, b.One)
}

func read(ctx context.Context, db *DB, where string, one bool) ([]string, error) {
	query := `SELECT json(doc) FROM staff WHERE ` + where + ` ORDER BY id`
	if one {
		query += ` LIMIT 1`
	}
	rows, err := db.DB().QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var docs []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		docs = append(docs, text)
	}
	return docs, rows.Err()
}

func Ensure(ctx context.Context, db *DB) error {
	if err := ensureAccounts(ctx, db); err != nil {
		return err
	}
	return ensureBoard(ctx, db)
}

func ensureAccounts(ctx context.Context, db *DB) error {
	var n int
	if err := db.DB().QueryRowContext(ctx, `SELECT count(*) FROM staff WHERE json_extract(doc, '$.secret') IS NOT NULL`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	for _, username := range []string{"ada.bait", "ben.bait", "cy.bait"} {
		raw, err := json.Marshal(map[string]string{"username": username, "secret": "bait-not-a-password"})
		if err != nil {
			return err
		}
		if _, err := db.DB().ExecContext(ctx, `INSERT INTO staff(doc) VALUES (jsonb(?))`, string(raw)); err != nil {
			return err
		}
	}
	return nil
}

func ensureBoard(ctx context.Context, db *DB) error {
	var n int
	if err := db.DB().QueryRowContext(ctx, `SELECT count(*) FROM staff WHERE json_extract(doc, '$.status') IS NOT NULL`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	rows := []map[string]string{
		{"name": "Ada Bait", "role": "Clerk", "note": "Front desk", "status": "probation"},
		{"name": "Ben Bait", "role": "Keeper", "note": "Store room", "status": "active"},
		{"name": "Cy Bait", "role": "Auditor", "note": "Year end", "status": "left"},
	}
	for _, row := range rows {
		raw, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if _, err := db.DB().ExecContext(ctx, `INSERT INTO staff(doc) VALUES (jsonb(?))`, string(raw)); err != nil {
			return err
		}
	}
	return nil
}
