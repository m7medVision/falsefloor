package honeypot

import "time"

type Match struct {
	RuleID  int
	Message string
}

type Record struct {
	ID        int64
	Name      string
	Role      string
	Note      string
	Status    string
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}
