package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	getMonkeys() ([]Monkey, error)
	getMonkeyById(id int) (*Monkey, error)
	createMonkey(name string, age int) error
}

type repository struct {
	db *pgx.Conn
}

func (r *repository) getMonkeys() ([]Monkey, error) {
	var monkeys []Monkey
	rows, err := r.db.Query(context.Background(), "SELECT * FROM crudmonkey")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var mnk Monkey
		if err := rows.Scan(&mnk.Id, &mnk.Name, &mnk.Age); err != nil {
			return nil, err
		}

		monkeys = append(monkeys, mnk)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return monkeys, nil
}

func (r *repository) getMonkeyById(id int) (*Monkey, error) {
	var mnk Monkey

	row := r.db.QueryRow(context.Background(), "SELECT * FROM crudmonkey WHERE id = $1", id)
	if err := row.Scan(&mnk.Id, &mnk.Name, &mnk.Age); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMonkeyNotFound
		}
		return nil, err
	}

	return &mnk, nil
}

func (r *repository) createMonkey(name string, age int) error {
	_, err := r.db.Exec(context.Background(), "INSERT INTO crudMonkey(name,age) VALUES ($1, $2)", name, age)
	if err != nil {
		return err
	}
	return nil
}
