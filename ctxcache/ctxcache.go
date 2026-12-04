package ctxcache

import (
	"context"

	"github.com/theopenlane/utils/contextx"
)

// Cache is a typed map carried on a context under its own key
// the map is shared by every context derived from the one it was installed on, so writes are seen across the operation
type Cache[K comparable, V any] struct {
	// key is the context key the map is stored under, distinct for every cache
	key contextx.Key[map[K]V]
}

// New returns a cache with its own context key, declared once per cache at package level
func New[K comparable, V any]() Cache[K, V] {
	return Cache[K, V]{key: contextx.NewKey[map[K]V]()}
}

// From returns the map installed on the context, false when none was installed
func (c Cache[K, V]) From(ctx context.Context) (map[K]V, bool) {
	return c.key.Get(ctx)
}

// Ensure returns the map installed on the context, installing an empty one on the returned context when there is none
func (c Cache[K, V]) Ensure(ctx context.Context) (context.Context, map[K]V) {
	if cache, ok := c.key.Get(ctx); ok {
		return ctx, cache
	}

	cache := map[K]V{}

	return c.key.Set(ctx, cache), cache
}

// Install returns a context carrying the map, replacing any map installed before
func (c Cache[K, V]) Install(ctx context.Context, cache map[K]V) context.Context {
	return c.key.Set(ctx, cache)
}

// Get returns the value cached under the key, false when the context has no map or the map has no value for the key
func (c Cache[K, V]) Get(ctx context.Context, key K) (V, bool) {
	cache, _ := c.key.Get(ctx)
	value, ok := cache[key]

	return value, ok
}
