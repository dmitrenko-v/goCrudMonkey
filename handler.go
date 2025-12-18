package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type handler struct {
	s Service
}

type createMonkeyRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Handler func(w http.ResponseWriter, r *http.Request) error

func (h *handler) getCrudMonkeysHandler(w http.ResponseWriter, r *http.Request) error {
	monkeys, err := h.s.getMonkeys()
	if err != nil {
		return err
	}

	fmt.Println(monkeys)

	json.NewEncoder(w).Encode(monkeys)
	return nil
}

func (h *handler) getCrudMonkeyByIdHandler(w http.ResponseWriter, r *http.Request) error {
	id := r.URL.Path[len("/crudMonkey/"):]

	intId, err := strconv.Atoi(id)
	if err != nil {
		return ErrInvalidMonkeyId
	}

	monkey, err := h.s.getMonkeyById(intId)
	if err != nil {
		return err
	}

	json.NewEncoder(w).Encode(*monkey)
	return nil
}

func (h *handler) createCrudMonkeyHandler(w http.ResponseWriter, r *http.Request) error {
	var monkey createMonkeyRequest

	err := json.NewDecoder(r.Body).Decode(&monkey)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest) // here we just return immediately without handling this error later
		return nil
	}

	err = h.s.createMonkey(monkey.Name, monkey.Age)
	if err != nil {
		return err
	}

	return nil
}

func MakeHandler(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {

			if errors.Is(err, ErrMonkeyNotFound) {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}

			if errors.Is(err, ErrInvalidMonkeyAge) ||
				errors.Is(err, ErrInvalidMonkeyId) ||
				errors.Is(err, ErrInvalidMonkeyName) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			fmt.Println(err)
		}
	}
}
