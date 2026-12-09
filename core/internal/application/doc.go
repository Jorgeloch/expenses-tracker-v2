// Package application holds the ports (interfaces) the use cases need from the
// infrastructure. The use cases themselves live in sub-packages per module (user, …) and
// their input/output types in <module>/dto (cross-entity ones in dto). Use cases depend only on the domain, dto and these ports,
// never on Gin, GORM or other concrete libraries.
package application
