package ctxcache

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureInstallsOnce(t *testing.T) {
	cache := New[string, int]()

	ctx, values := cache.Ensure(context.Background())
	values["a"] = 1

	ctx, again := cache.Ensure(ctx)
	again["b"] = 2

	got, ok := cache.From(ctx)
	require.True(t, ok)
	assert.Equal(t, map[string]int{"a": 1, "b": 2}, got)
}

func TestGetWithoutCache(t *testing.T) {
	cache := New[string, int]()

	_, ok := cache.Get(context.Background(), "a")
	assert.False(t, ok)

	_, ok = cache.From(context.Background())
	assert.False(t, ok)
}

func TestInstallAndGet(t *testing.T) {
	cache := New[string, int]()
	ctx := cache.Install(context.Background(), map[string]int{"a": 1})

	value, ok := cache.Get(ctx, "a")
	assert.True(t, ok)
	assert.Equal(t, 1, value)

	_, ok = cache.Get(ctx, "b")
	assert.False(t, ok)
}

func TestCachesAreIndependent(t *testing.T) {
	first := New[string, int]()
	second := New[string, int]()

	ctx := first.Install(context.Background(), map[string]int{"a": 1})

	_, ok := second.From(ctx)
	assert.False(t, ok)
}
