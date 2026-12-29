# Core modules

Domain modules live in this directory once business work begins. Each module
owns its domain logic, persistence adapters, and application services behind
explicit interfaces. Modules must not import each other's internals; cross-module
coordination goes through application services or shared interfaces.

No FALA domain modules are implemented yet. The only existing packages are
platform concerns under `internal/config`, `internal/logging`, `internal/database`,
and `internal/httpapi`.
