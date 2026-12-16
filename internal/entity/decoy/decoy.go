package decoy

import "time"

const (
	_fakeToken       = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhZG1pbiIsInJvbGUiOiJhZG1pbiJ9.fake-signature"
	_defaultUsername = "admin"
	_defaultRole     = "admin"
)

type User struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	Email    string `json:"email"`
}

type ConfigEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type LegacyStaff struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Note   string `json:"note"`
	Status string `json:"status"`
}

type Session struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func NewSession(username string) Session {
	if username == "" {
		username = _defaultUsername
	}

	return Session{Token: _fakeToken, Username: username, Role: _defaultRole}
}

type QueryResult struct {
	Error   string     `json:"error"`
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

func NewQueryResult() QueryResult {
	return QueryResult{
		Error:   `near "FROM": syntax error`,
		Columns: []string{},
		Rows:    [][]string{},
	}
}

type Hit struct {
	Endpoint  string
	Method    string
	ClientIP  string
	UserAgent string
	Username  string
	At        time.Time
}
