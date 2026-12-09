// Package repository declares the persistence ports of the domain.
//
// Every method takes a ctx (which carries the transaction and the acting user) and, for
// user data, the owner's ID: a row of another user is reported as domainerr.ErrNotFound,
// never as forbidden, so IDs can't be probed. Soft-deleted rows are invisible to every
// method, and every delete is a soft delete.
package repository
