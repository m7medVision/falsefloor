package staff

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	staffentity "github.com/m7medvision/falsefloor/internal/entity/staff"
	staffrepo "github.com/m7medvision/falsefloor/internal/repo/staff"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

type Repo struct {
	db *antdb.DB
}

var (
	_ staffrepo.Writer = (*Repo)(nil)
	_ staffrepo.Reader = (*Repo)(nil)
)

func NewRepo(db *antdb.DB) *Repo {
	return &Repo{db: db}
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

func (r *Repo) Create(ctx context.Context, person staffentity.Staff) (staffentity.Staff, error) {
	now := time.Now().UTC()
	person.Version = 1
	person.CreatedAt = now
	person.UpdatedAt = now

	raw, err := json.Marshal(documentOf(person))
	if err != nil {
		return staffentity.Staff{}, err
	}

	result, err := r.db.App().DB().ExecContext(ctx, `INSERT INTO staff(doc) VALUES (jsonb(?))`, string(raw))
	if err != nil {
		return staffentity.Staff{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return staffentity.Staff{}, err
	}

	person.ID = staffentity.ID(id)

	return person, nil
}

func (r *Repo) Save(ctx context.Context, person staffentity.Staff, loadedVersion int64) (staffentity.Staff, error) {
	person.Version = loadedVersion + 1
	person.UpdatedAt = time.Now().UTC()

	raw, err := json.Marshal(documentOf(person))
	if err != nil {
		return staffentity.Staff{}, err
	}

	result, err := r.db.App().DB().ExecContext(ctx, `
		UPDATE staff
		SET doc = jsonb(?)
		WHERE id = ? AND json_extract(doc, '$.version') = ?`,
		string(raw), person.ID, loadedVersion)
	if err != nil {
		return staffentity.Staff{}, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return staffentity.Staff{}, err
	}

	if n == 0 {
		return staffentity.Staff{}, staffentity.ErrConflict
	}

	return person, nil
}

func (r *Repo) Load(ctx context.Context, id staffentity.ID) (staffentity.Staff, error) {
	doc, err := r.load(ctx, id)
	if err != nil {
		return staffentity.Staff{}, err
	}

	return staffOf(doc, id), nil
}

func (r *Repo) Get(ctx context.Context, id staffentity.ID) (staffentity.Staff, error) {
	return r.Load(ctx, id)
}

func (r *Repo) List(ctx context.Context, text string) ([]staffentity.Staff, error) {
	var (
		rows *sql.Rows
		err  error
	)

	if text == "" {
		rows, err = r.db.App().DB().QueryContext(ctx, `SELECT id, json(doc) FROM staff ORDER BY id`)
	} else {
		pattern := like(text)
		rows, err = r.db.App().DB().QueryContext(ctx, `
			SELECT id, json(doc) FROM staff
			WHERE json_extract(doc, '$.name') LIKE ? ESCAPE '\'
			   OR json_extract(doc, '$.role') LIKE ? ESCAPE '\'
			ORDER BY id`, pattern, pattern)
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var people []staffentity.Staff

	for rows.Next() {
		var (
			id   int64
			body string
		)

		if err := rows.Scan(&id, &body); err != nil {
			return nil, err
		}

		doc, err := documentFrom(body)
		if err != nil {
			return nil, err
		}

		people = append(people, staffOf(doc, staffentity.ID(id)))
	}

	return people, rows.Err()
}

func (r *Repo) load(ctx context.Context, id staffentity.ID) (document, error) {
	var text string

	err := r.db.App().DB().QueryRowContext(ctx, `SELECT json(doc) FROM staff WHERE id = ?`, id).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return document{}, staffentity.ErrNotFound
	}

	if err != nil {
		return document{}, err
	}

	return documentFrom(text)
}

func documentOf(person staffentity.Staff) document {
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

func staffOf(doc document, id staffentity.ID) staffentity.Staff {
	return staffentity.Staff{
		ID:        id,
		Name:      doc.Name,
		Role:      doc.Role,
		Note:      doc.Note,
		Status:    staffentity.Status(doc.Status),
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
