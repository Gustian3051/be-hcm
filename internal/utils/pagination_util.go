package utils

import (
	"context"

	"gorm.io/gorm"
)

// MaxPageSize bounds the limit a client can ask for.
const MaxPageSize = 200

type pageKey struct{}

type page struct{ limit, offset int }

// WithPage asks list queries made with this context for one page only.
func WithPage(ctx context.Context, limit, offset int) context.Context {
	return context.WithValue(ctx, pageKey{}, page{limit: min(limit, MaxPageSize), offset: max(offset, 0)})
}

// Paginate applies the page of the context. Without one, all rows are returned.
func Paginate(ctx context.Context) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		requested, ok := ctx.Value(pageKey{}).(page)
		if !ok {
			return db
		}
		return db.Limit(requested.limit).Offset(requested.offset)
	}
}
