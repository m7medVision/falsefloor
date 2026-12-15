package honeypot

import "context"

type Person struct {
	ID        int64
	Username  string
	Attribute bool
}

type People interface {
	Get(ctx context.Context, id int64) (Person, error)
	Open(ctx context.Context, username string) (Person, error)
	CloseReal(ctx context.Context, id int64) error
}

type Sandbox interface {
	Read(ctx context.Context) ([]string, error)
}
