package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	entity "github.com/m7medvision/falsefloor/internal/entity/staff"
	entitycommand "github.com/m7medvision/falsefloor/internal/entity/staff/command"
	entityquery "github.com/m7medvision/falsefloor/internal/entity/staff/query"
)

type Person struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Note      string    `json:"note"`
	Status    string    `json:"status"`
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func From(person entityquery.Staff) Person {
	return Person{
		ID:        int64(person.ID),
		Name:      person.Name,
		Role:      person.Role,
		Note:      person.Note,
		Status:    string(person.Status),
		Version:   person.Version,
		CreatedAt: person.CreatedAt,
		UpdatedAt: person.UpdatedAt,
	}
}

func FromCommand(person entitycommand.Staff) Person {
	return Person{
		ID:        int64(person.ID),
		Name:      person.Name,
		Role:      person.Role,
		Note:      person.Note,
		Status:    string(person.Status),
		Version:   person.Version,
		CreatedAt: person.CreatedAt,
		UpdatedAt: person.UpdatedAt,
	}
}

func Error(err error) error {
	switch {
	case errors.Is(err, entity.ErrNotFound):
		return huma.NewError(http.StatusNotFound, err.Error())
	case errors.Is(err, entity.ErrConflict):
		return huma.NewError(http.StatusConflict, err.Error())
	default:
		return huma.NewError(http.StatusUnprocessableEntity, err.Error())
	}
}
