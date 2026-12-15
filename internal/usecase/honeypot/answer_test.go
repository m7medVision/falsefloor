package honeypot

import (
	"context"
	"testing"

	entity "honeypot_golang/internal/entity/honeypot"
	repo "honeypot_golang/internal/repo/honeypot"
)

type people struct {
	person repo.Person
	closed bool
}

func (p *people) Get(context.Context, int64) (repo.Person, error) {
	return p.person, nil
}

func (p *people) Open(context.Context, string) (repo.Person, error) {
	return p.person, nil
}

func (p *people) CloseReal(context.Context, int64) error {
	p.closed = true
	p.person.Attribute = false
	return nil
}

type box struct {
	docs []string
	read int
}

func (b *box) Read(context.Context) ([]string, error) {
	b.read++
	return b.docs, nil
}

type counter struct {
	n int
}

func (c *counter) Apply([]string) (entity.Outcome, bool) {
	c.n++
	return entity.Outcome{}, false
}

func TestMarkedPersonSkipsRules(t *testing.T) {
	store := &people{person: repo.Person{ID: 7, Attribute: false}}
	sandbox := &box{docs: []string{`{"name":"Ada Bait"}`}}
	rule := &counter{}
	out, err := (Answer{People: store}).Run(context.Background(), 7, []string{"attack-sqli"}, Policy{
		Sandbox: sandbox,
		Rules:   []entity.Rule{rule},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rule.n != 0 || sandbox.read != 1 || out.Docs[0] != `{"name":"Ada Bait"}` {
		t.Fatalf("rules %d read %d %+v", rule.n, sandbox.read, out)
	}
	if store.closed {
		t.Fatal("closed a person who was already marked")
	}
}

func TestSandboxClosesReal(t *testing.T) {
	store := &people{person: repo.Person{ID: 7, Attribute: true}}
	sandbox := &box{docs: []string{`{"name":"Ada Bait"}`}}
	out, err := (Answer{People: store}).Run(context.Background(), 7, []string{"attack-sqli"}, Policy{
		Sandbox: sandbox,
		Rules:   entity.Rules(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !store.closed || out.Kind != entity.Sandbox {
		t.Fatalf("closed %v %+v", store.closed, out)
	}
}

func TestSentenceLeavesRealOpen(t *testing.T) {
	store := &people{person: repo.Person{ID: 8, Attribute: true}}
	out, err := (Answer{People: store}).Run(context.Background(), 8, []string{"attack-rce"}, Policy{
		Sandbox: &box{},
		Rules:   entity.Rules(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.closed || out.Status != 422 || out.Body != "Could not read that request." {
		t.Fatalf("closed %v %+v", store.closed, out)
	}
}
