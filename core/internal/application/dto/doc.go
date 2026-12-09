// Package dto holds use-case input/output types that don't belong to a single entity
// (e.g. pagination or date-range filters shared across modules).
//
// DTOs tied to an entity live next to its use cases, in <module>/dto (e.g. user/dto).
// Conventions for both: one struct per file, named <UseCaseName>RequestDTO for inputs and
// <UseCaseName>ResponseDTO for outputs; plain data with no behaviour, since validation
// happens in the use cases and the domain.
package dto
