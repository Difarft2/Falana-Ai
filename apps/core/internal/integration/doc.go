// Package integration contains opt-in PostgreSQL integration tests.
//
// The tests run only with the integration build tag and FALA_TEST_DATABASE_URL
// pointing at an isolated development/testing database. They create and remove
// a dedicated schema and never modify server configuration or existing data.
package integration
