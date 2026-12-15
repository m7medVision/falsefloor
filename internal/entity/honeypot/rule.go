package honeypot

import "strings"

type Kind int

const (
	Pass Kind = iota
	Sandbox
	Sentence
)

type Outcome struct {
	Kind   Kind
	Status int
	Body   string
}

type Rule interface {
	Apply(tags []string) (Outcome, bool)
}

type Policy struct {
	Rules []Rule
}

func (p Policy) Apply(tags []string) Outcome {
	if len(tags) == 0 {
		return Outcome{Kind: Pass}
	}
	for _, rule := range p.Rules {
		if out, ok := rule.Apply(tags); ok {
			return out
		}
	}
	return sentence(400)
}

func Rules() []Rule {
	return []Rule{Probe{}, SQLInjection{}, CommandInjection{}, Scanner{}, OtherAttack{}}
}

type Probe struct{}

func (Probe) Apply(tags []string) (Outcome, bool) {
	if has(tags, "probe") {
		return sentence(422), true
	}
	return Outcome{}, false
}

type SQLInjection struct{}

func (SQLInjection) Apply(tags []string) (Outcome, bool) {
	if has(tags, "attack-sqli", "OWASP_CRS/ATTACK-SQLI") {
		return Outcome{Kind: Sandbox, Status: 200}, true
	}
	return Outcome{}, false
}

type CommandInjection struct{}

func (CommandInjection) Apply(tags []string) (Outcome, bool) {
	if has(tags, "attack-rce", "OWASP_CRS/ATTACK-RCE") {
		return sentence(422), true
	}
	return Outcome{}, false
}

type Scanner struct{}

func (Scanner) Apply(tags []string) (Outcome, bool) {
	if has(tags, "attack-reputation-scanner") {
		return Outcome{Kind: Sentence, Status: 404, Body: "Not found."}, true
	}
	return Outcome{}, false
}

type OtherAttack struct{}

func (OtherAttack) Apply(tags []string) (Outcome, bool) {
	for _, tag := range tags {
		if strings.HasPrefix(tag, "attack-") || strings.HasPrefix(tag, "OWASP_CRS/ATTACK-") {
			return sentence(422), true
		}
	}
	return Outcome{}, false
}

func sentence(status int) Outcome {
	return Outcome{Kind: Sentence, Status: status, Body: "Could not read that request."}
}

func has(tags []string, want ...string) bool {
	for _, tag := range tags {
		for _, item := range want {
			if tag == item {
				return true
			}
		}
	}
	return false
}
