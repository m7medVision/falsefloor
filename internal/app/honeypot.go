package app

import (
	"strings"

	"honeypot_golang/internal/controller/restapi/v1/staff"
	entity "honeypot_golang/internal/entity/honeypot"
	"honeypot_golang/internal/honeypot/bait"
	usecase "honeypot_golang/internal/usecase/honeypot"
)

func Routes(db *bait.DB) map[string]usecase.Policy {
	accounts := bait.Accounts{DB: db}
	board := bait.Board{DB: db}
	one := bait.Board{DB: db, One: true}
	rules := entity.Rules()
	out := map[string]usecase.Policy{}
	for _, op := range staff.Operations() {
		policy := usecase.Policy{Rules: rules, Sandbox: board}
		if op.Path == "/login" {
			policy.Sandbox = accounts
		}
		if strings.Contains(op.Path, "{id}") {
			policy.Sandbox = one
		}
		out[op.Method+" "+op.Path] = policy
	}
	return out
}
