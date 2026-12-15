package app

import (
	"context"
	"net/http"

	"honeypot_golang/internal/controller/restapi/v1/staff"
	honeypotentity "honeypot_golang/internal/entity/honeypot"
	staffentity "honeypot_golang/internal/entity/staff"
	staffrepo "honeypot_golang/internal/repo/staff"
	honeypotusecase "honeypot_golang/internal/usecase/honeypot"
	staffcommand "honeypot_golang/internal/usecase/staff/command"
	staffquery "honeypot_golang/internal/usecase/staff/query"
)

type lookupQueries struct {
	real  staffrepo.Reader
	guard honeypotusecase.Guard
}

func (q lookupQueries) Get(ctx context.Context, id staffentity.ID) (staffentity.Staff, error) {
	return q.real.Get(ctx, id)
}

func (q lookupQueries) List(ctx context.Context, query string) ([]staffentity.Staff, error) {
	result, err := q.guard.Lookup(ctx, query)
	if err != nil {
		return nil, err
	}
	if result.Triggered {
		return staffFrom(result.Records), nil
	}
	return q.real.List(ctx, query)
}

func staffFrom(records []honeypotentity.Record) []staffentity.Staff {
	people := make([]staffentity.Staff, 0, len(records))
	for _, record := range records {
		people = append(people, staffentity.Staff{
			ID:        staffentity.ID(record.ID),
			Name:      record.Name,
			Role:      record.Role,
			Note:      record.Note,
			Status:    staffentity.Status(record.Status),
			Version:   record.Version,
			CreatedAt: record.CreatedAt,
			UpdatedAt: record.UpdatedAt,
		})
	}
	return people
}

func mount(mux *http.ServeMux, commands staffcommand.Commands, queries staffquery.Queries) {
	staff.Mount(mux, commands, queries)
}
