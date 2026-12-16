package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/sqlite"
	_ "modernc.org/sqlite"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entitycommand "github.com/m7medvision/falsefloor/internal/entity/staff/command"
	entityquery "github.com/m7medvision/falsefloor/internal/entity/staff/query"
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
	Records ant.Table[Record]
}

func DSN(path string) string {
	return "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
}

func Open(ctx context.Context, path string) (*DB, error) {
	if path == "" {
		path = "data/fort.db"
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

type document struct {
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Note      string    `json:"note"`
	Status    string    `json:"status"`
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (db *DB) Create(ctx context.Context, person entitycommand.Staff) (entitycommand.Staff, error) {
	now := time.Now().UTC()
	person.Version = 1
	person.CreatedAt = now
	person.UpdatedAt = now
	raw, err := json.Marshal(documentOf(person))
	if err != nil {
		return entitycommand.Staff{}, err
	}
	result, err := db.DB().ExecContext(ctx, `INSERT INTO staff(doc) VALUES (jsonb(?))`, string(raw))
	if err != nil {
		return entitycommand.Staff{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return entitycommand.Staff{}, err
	}
	person.ID = entity.ID(id)
	return person, nil
}

func (db *DB) Save(ctx context.Context, person entitycommand.Staff, loadedVersion int64) (entitycommand.Staff, error) {
	person.Version = loadedVersion + 1
	person.UpdatedAt = time.Now().UTC()
	raw, err := json.Marshal(documentOf(person))
	if err != nil {
		return entitycommand.Staff{}, err
	}
	result, err := db.DB().ExecContext(ctx, `
		UPDATE staff
		SET doc = jsonb(?)
		WHERE id = ? AND json_extract(doc, '$.version') = ?`,
		string(raw), person.ID, loadedVersion)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return entitycommand.Staff{}, err
	}
	if n == 0 {
		return entitycommand.Staff{}, entity.ErrConflict
	}
	return person, nil
}

func (db *DB) Load(ctx context.Context, id entity.ID) (entitycommand.Staff, error) {
	doc, err := db.load(ctx, id)
	if err != nil {
		return entitycommand.Staff{}, err
	}
	return commandOf(doc, id), nil
}

func (db *DB) Get(ctx context.Context, id entity.ID) (entityquery.Staff, error) {
	doc, err := db.load(ctx, id)
	if err != nil {
		return entityquery.Staff{}, err
	}
	return queryOf(doc, id), nil
}

func (db *DB) List(ctx context.Context, query string) ([]entityquery.Staff, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if query == "" {
		rows, err = db.DB().QueryContext(ctx, `SELECT id, json(doc) FROM staff ORDER BY id`)
	} else {
		pattern := like(query)
		rows, err = db.DB().QueryContext(ctx, `
			SELECT id, json(doc) FROM staff
			WHERE json_extract(doc, '$.name') LIKE ? ESCAPE '\'
			   OR json_extract(doc, '$.role') LIKE ? ESCAPE '\'
			ORDER BY id`, pattern, pattern)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var people []entityquery.Staff
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		doc, err := documentFrom(text)
		if err != nil {
			return nil, err
		}
		people = append(people, queryOf(doc, entity.ID(id)))
	}
	return people, rows.Err()
}

func (db *DB) Empty(ctx context.Context) (bool, error) {
	var n int
	err := db.DB().QueryRowContext(ctx, `SELECT count(*) FROM staff`).Scan(&n)
	return n == 0, err
}

func (db *DB) load(ctx context.Context, id entity.ID) (document, error) {
	var text string
	err := db.DB().QueryRowContext(ctx, `SELECT json(doc) FROM staff WHERE id = ?`, id).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return document{}, entity.ErrNotFound
	}
	if err != nil {
		return document{}, err
	}
	return documentFrom(text)
}

func documentOf(person entitycommand.Staff) document {
	return document{
		Name:      person.Name,
		Role:      person.Role,
		Note:      person.Note,
		Status:    string(person.Status),
		Version:   person.Version,
		CreatedAt: person.CreatedAt,
		UpdatedAt: person.UpdatedAt,
	}
}

func documentFrom(text string) (document, error) {
	var doc document
	err := json.Unmarshal([]byte(text), &doc)
	return doc, err
}

func commandOf(doc document, id entity.ID) entitycommand.Staff {
	return entitycommand.Staff{
		ID:        id,
		Name:      doc.Name,
		Role:      doc.Role,
		Note:      doc.Note,
		Status:    entity.Status(doc.Status),
		Version:   doc.Version,
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}
}

func queryOf(doc document, id entity.ID) entityquery.Staff {
	return entityquery.Staff{
		ID:        id,
		Name:      doc.Name,
		Role:      doc.Role,
		Note:      doc.Note,
		Status:    entity.Status(doc.Status),
		Version:   doc.Version,
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}
}

func like(query string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range query {
		if r == '\\' || r == '%' || r == '_' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('%')
	return b.String()
}
