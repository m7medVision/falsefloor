package decoy

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	decoyentity "github.com/m7medvision/falsefloor/internal/entity/decoy"
	decoyrepo "github.com/m7medvision/falsefloor/internal/repo/decoy"
	"github.com/m7medvision/falsefloor/pkg/antdb"
)

type Repo struct {
	db *antdb.DB
}

var (
	_ decoyrepo.Reader = (*Repo)(nil)
	_ decoyrepo.Writer = (*Repo)(nil)
)

func NewRepo(db *antdb.DB) *Repo {
	return &Repo{db: db}
}

type userDoc struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Email    string `json:"email"`
}

type configDoc struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type legacyStaffDoc struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Note   string `json:"note"`
	Status string `json:"status"`
}

type hitDoc struct {
	Endpoint  string    `json:"endpoint"`
	Method    string    `json:"method"`
	ClientIP  string    `json:"client_ip"`
	UserAgent string    `json:"user_agent"`
	Username  string    `json:"username"`
	At        time.Time `json:"at"`
}

func (r *Repo) Users(ctx context.Context) ([]decoyentity.User, error) {
	rows, err := r.db.App().DB().QueryContext(ctx, `SELECT json(doc) FROM decoy_users ORDER BY id`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []decoyentity.User

	for rows.Next() {
		var body string
		if err = rows.Scan(&body); err != nil {
			return nil, err
		}

		var doc userDoc
		if err = json.Unmarshal([]byte(body), &doc); err != nil {
			return nil, err
		}

		users = append(users, decoyentity.User{Username: doc.Username, Role: doc.Role, Email: doc.Email})
	}

	return users, rows.Err()
}

func (r *Repo) Config(ctx context.Context) ([]decoyentity.ConfigEntry, error) {
	rows, err := r.db.App().DB().QueryContext(ctx, `SELECT json(doc) FROM decoy_config ORDER BY id`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var entries []decoyentity.ConfigEntry

	for rows.Next() {
		var body string
		if err = rows.Scan(&body); err != nil {
			return nil, err
		}

		var doc configDoc
		if err = json.Unmarshal([]byte(body), &doc); err != nil {
			return nil, err
		}

		entries = append(entries, decoyentity.ConfigEntry{Key: doc.Key, Value: doc.Value})
	}

	return entries, rows.Err()
}

func (r *Repo) LegacyStaff(ctx context.Context) ([]decoyentity.LegacyStaff, error) {
	rows, err := r.db.App().DB().QueryContext(ctx, `SELECT id, json(doc) FROM decoy_legacy_staff ORDER BY id`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var people []decoyentity.LegacyStaff

	for rows.Next() {
		var (
			id   int64
			body string
		)

		if err = rows.Scan(&id, &body); err != nil {
			return nil, err
		}

		var doc legacyStaffDoc
		if err = json.Unmarshal([]byte(body), &doc); err != nil {
			return nil, err
		}

		people = append(people, decoyentity.LegacyStaff{
			ID:     id,
			Name:   doc.Name,
			Role:   doc.Role,
			Note:   doc.Note,
			Status: doc.Status,
		})
	}

	return people, rows.Err()
}

func (r *Repo) RecordHit(ctx context.Context, hit decoyentity.Hit) error {
	raw, err := json.Marshal(hitDoc{
		Endpoint:  hit.Endpoint,
		Method:    hit.Method,
		ClientIP:  hit.ClientIP,
		UserAgent: hit.UserAgent,
		Username:  hit.Username,
		At:        hit.At,
	})
	if err != nil {
		return fmt.Errorf("decoy - RecordHit - json.Marshal: %w", err)
	}

	_, err = r.db.App().DB().ExecContext(ctx, `INSERT INTO decoy_hits(doc) VALUES (jsonb(?))`, string(raw))

	return err
}

func (r *Repo) AddUsers(ctx context.Context, users []decoyentity.User) error {
	for _, user := range users {
		raw, err := json.Marshal(userDoc{Username: user.Username, Role: user.Role, Email: user.Email})
		if err != nil {
			return err
		}

		if _, err = r.db.App().DB().ExecContext(ctx, `INSERT INTO decoy_users(doc) VALUES (jsonb(?))`, string(raw)); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repo) AddConfig(ctx context.Context, entries []decoyentity.ConfigEntry) error {
	for _, entry := range entries {
		raw, err := json.Marshal(configDoc{Key: entry.Key, Value: entry.Value})
		if err != nil {
			return err
		}

		if _, err = r.db.App().DB().ExecContext(ctx, `INSERT INTO decoy_config(doc) VALUES (jsonb(?))`, string(raw)); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repo) AddLegacyStaff(ctx context.Context, people []decoyentity.LegacyStaff) error {
	for _, person := range people {
		raw, err := json.Marshal(legacyStaffDoc{
			Name:   person.Name,
			Role:   person.Role,
			Note:   person.Note,
			Status: person.Status,
		})
		if err != nil {
			return err
		}

		if _, err = r.db.App().DB().ExecContext(ctx, `INSERT INTO decoy_legacy_staff(doc) VALUES (jsonb(?))`, string(raw)); err != nil {
			return err
		}
	}

	return nil
}
