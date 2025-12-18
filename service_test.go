package main

import (
	"errors"
	"testing"
)

type mockRepo struct{}

var testMonkey = Monkey{1, "monkey", 5}
var testRepo = mockRepo{}
var s = service{&testRepo}

func (r *mockRepo) getMonkeys() ([]Monkey, error) {
	var monkeys []Monkey
	return monkeys, nil
}

func (r *mockRepo) getMonkeyById(id int) (*Monkey, error) {
	if id != testMonkey.Id {
		return nil, ErrMonkeyNotFound
	}

	return &testMonkey, nil
}

func (r *mockRepo) createMonkey(name string, age int) error {
	return nil
}

func TestGetMonkeys(t *testing.T) {
	_, err := s.getMonkeys()
	if err != nil {
		t.Error(err)
	}
}

func TestGetMonkeyByIdExistingId(t *testing.T) {
	monkey, err := s.getMonkeyById(1)

	if err != nil ||
		monkey.Name != testMonkey.Name ||
		monkey.Age != testMonkey.Age ||
		monkey.Id != testMonkey.Id {
		t.Error()
	}
}

func TestGetMonkeyByNotExistingId(t *testing.T) {
	_, err := s.getMonkeyById(2)

	if !errors.Is(err, ErrMonkeyNotFound) {
		t.Error()
	}
}

func TestCreateValidMonkey(t *testing.T) {
	err := s.createMonkey("monkey", 5)

	if err != nil {
		t.Error()
	}
}

func TestCreateMonkeyWithInvalidName(t *testing.T) {
	err := s.createMonkey("", 5)

	if !errors.Is(err, ErrInvalidMonkeyName) {
		t.Error()
	}
}

func TestCreateMonkeyWithInvalidAge(t *testing.T) {
	err := s.createMonkey("monkey", -10)

	if !errors.Is(err, ErrInvalidMonkeyAge) {
		t.Error()
	}
}
