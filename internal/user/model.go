// Package user is an EXAMPLE feature (module "example-user"). It shows the
// layout every feature follows: model, errors, service (business rules and
// the Repository interface it needs), a Mongo repository and Huma handlers.
// Remove it when it is not needed (see README, "Remover um módulo").
package user

import "time"

// User is the domain entity. It has no json/bson tags: the handler and the
// repository own their own representations.
type User struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
