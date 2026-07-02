// Package router assembles the chi-based /api/v1 route table and wires the
// fixed middleware chain (correlation -> CORS -> recovery -> rate-limit ->
// auth). The full route table is implemented in later tasks.
package router
