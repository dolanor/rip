package rip

import "context"

// CustomEntityProvider implements [EntityProvider] using just the supplied functions.
// A nil function returns [ErrNotImplemented] and is omitted from the route's OpenAPI schema.
type CustomEntityProvider[Ent any] struct {
	CreateFunc func(ctx context.Context, ent Ent) (Ent, error)
	GetFunc    func(ctx context.Context, id string) (Ent, error)
	UpdateFunc func(ctx context.Context, ent Ent) error
	DeleteFunc func(ctx context.Context, id string) error
	ListFunc   func(ctx context.Context, offset, limit int) ([]Ent, error)
}

func (p CustomEntityProvider[Ent]) Create(ctx context.Context, ent Ent) (Ent, error) {
	if p.CreateFunc == nil {
		var zero Ent
		return zero, ErrNotImplemented
	}
	return p.CreateFunc(ctx, ent)
}

func (p CustomEntityProvider[Ent]) Get(ctx context.Context, id string) (Ent, error) {
	if p.GetFunc == nil {
		var zero Ent
		return zero, ErrNotImplemented
	}
	return p.GetFunc(ctx, id)
}

func (p CustomEntityProvider[Ent]) Update(ctx context.Context, ent Ent) error {
	if p.UpdateFunc == nil {
		return ErrNotImplemented
	}
	return p.UpdateFunc(ctx, ent)
}

func (p CustomEntityProvider[Ent]) Delete(ctx context.Context, id string) error {
	if p.DeleteFunc == nil {
		return ErrNotImplemented
	}
	return p.DeleteFunc(ctx, id)
}

func (p CustomEntityProvider[Ent]) List(ctx context.Context, offset, limit int) ([]Ent, error) {
	if p.ListFunc == nil {
		return nil, ErrNotImplemented
	}
	return p.ListFunc(ctx, offset, limit)
}
