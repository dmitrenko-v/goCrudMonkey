package main

import "errors"

var (
	ErrMonkeyNotFound    = errors.New("Monkey with given id not found")
	ErrInvalidMonkeyName = errors.New("Monkey name must be between 5 and 50 characters")
	ErrInvalidMonkeyAge  = errors.New("Monkey age cannot be negative")
	ErrInvalidMonkeyId   = errors.New("Id of monkey must be numeric")
)
