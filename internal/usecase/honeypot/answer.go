package honeypot

import (
	"context"

	entity "honeypot_golang/internal/entity/honeypot"
	repo "honeypot_golang/internal/repo/honeypot"
)

type Policy struct {
	Sandbox repo.Sandbox
	Rules   []entity.Rule
}

func (p Policy) Apply(tags []string) entity.Outcome {
	return (entity.Policy{Rules: p.Rules}).Apply(tags)
}

type Answer struct {
	People repo.People
}

type Output struct {
	Kind   entity.Kind
	Status int
	Body   string
	Docs   []string
	Person repo.Person
}

func (a Answer) Login(ctx context.Context, username string, tags []string, policy Policy) (Output, error) {
	person, err := a.People.Open(ctx, username)
	if err != nil {
		return Output{}, err
	}
	if !person.Attribute {
		docs, err := policy.Sandbox.Read(ctx)
		if err != nil {
			return Output{}, err
		}
		return Output{Kind: entity.Sandbox, Status: 200, Docs: docs, Person: person}, nil
	}
	out, err := a.finish(ctx, person.ID, tags, policy)
	out.Person = person
	return out, err
}

func (a Answer) Run(ctx context.Context, personID int64, tags []string, policy Policy) (Output, error) {
	if personID != 0 {
		person, err := a.People.Get(ctx, personID)
		if err == nil && !person.Attribute {
			docs, err := policy.Sandbox.Read(ctx)
			if err != nil {
				return Output{}, err
			}
			return Output{Kind: entity.Sandbox, Status: 200, Docs: docs, Person: person}, nil
		}
	}
	return a.finish(ctx, personID, tags, policy)
}

func (a Answer) finish(ctx context.Context, personID int64, tags []string, policy Policy) (Output, error) {
	switch out := policy.Apply(tags); out.Kind {
	case entity.Sandbox:
		if personID != 0 {
			if err := a.People.CloseReal(ctx, personID); err != nil {
				return Output{}, err
			}
		}
		docs, err := policy.Sandbox.Read(ctx)
		if err != nil {
			return Output{}, err
		}
		return Output{Kind: entity.Sandbox, Status: 200, Docs: docs}, nil
	case entity.Sentence:
		return Output{Kind: entity.Sentence, Status: out.Status, Body: out.Body}, nil
	default:
		return Output{Kind: entity.Pass}, nil
	}
}
