package main

import "backend/internal/users"

// models lists every table to auto-migrate. Add new models here.
var models = []any{
	&users.User{},
	// &courses.Course{},
}
