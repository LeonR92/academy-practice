package server

import "backend/internal/users"

// Models lists every table to auto-migrate. Add new models here.
var Models = []any{
	&users.User{},
	// &courses.Course{},
}
