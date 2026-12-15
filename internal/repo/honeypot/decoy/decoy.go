package decoy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"time"

	sqlite "modernc.org/sqlite"

	entity "honeypot_golang/internal/entity/honeypot"
)

type Database struct {
	db   *sql.DB
	conn *sql.Conn
	mu   sync.Mutex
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

func Open(ctx context.Context, path string) (*Database, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := conn.Raw(func(driverConn any) error {
		registerer, ok := driverConn.(sqlite.AuthorizerRegisterer)
		if !ok {
			return errors.New("sqlite connection has no authorizer")
		}
		return registerer.RegisterAuthorizer(authorize)
	}); err != nil {
		_ = conn.Close()
		_ = db.Close()
		return nil, err
	}
	return &Database{db: db, conn: conn}, nil
}

func (d *Database) Close() error {
	err := d.conn.Close()
	if closeErr := d.db.Close(); err == nil {
		err = closeErr
	}
	return err
}

func (d *Database) Lookup(ctx context.Context, input string) ([]entity.Record, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, err := d.conn.QueryContext(ctx, lookupQuery(input))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []entity.Record
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		record, err := recordFrom(id, text)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func lookupQuery(input string) string {
	return `
		SELECT id, json(doc) FROM staff
		WHERE json_extract(doc, '$.name') LIKE '%` + input + `%'
		   OR json_extract(doc, '$.role') LIKE '%` + input + `%'
		ORDER BY id`
}

func recordFrom(id int64, text string) (entity.Record, error) {
	var doc document
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return entity.Record{}, err
	}
	return entity.Record{
		ID:        id,
		Name:      doc.Name,
		Role:      doc.Role,
		Note:      doc.Note,
		Status:    doc.Status,
		Version:   doc.Version,
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}, nil
}

func authorize(action sqlite.AuthorizerActionCode, _, _, _, _ string) sqlite.AuthorizerReturnCode {
	switch action {
	case sqlite.AuthSelect, sqlite.AuthRead, sqlite.AuthFunction:
		return sqlite.AuthorizerOK
	default:
		return sqlite.AuthorizerDeny
	}
}
