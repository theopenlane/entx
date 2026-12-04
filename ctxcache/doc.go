// Package ctxcache provides typed maps carried on a context, for caches scoped to one operation such as an ingest
// batch or an enrichment run, so callers deep in the operation share them without threading them through every call
package ctxcache
