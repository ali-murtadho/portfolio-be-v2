package internal

// This file pins dependencies that are added during scaffolding (Task 1) but
// not yet referenced by implementation code. Keeping these blank imports
// ensures `go mod tidy` retains them in go.mod until the tasks that implement
// the corresponding features import them directly:
//
//   - golang-migrate      -> database schema migrations (Task 3)
//   - pgregory.net/rapid  -> property-based tests (optional test tasks)
//
// Remove the corresponding line here once a package imports the dependency for
// real.
import (
	_ "github.com/golang-migrate/migrate/v4"
	_ "pgregory.net/rapid"
)
