package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	db, err := pgx.Connect(context.Background(), os.Getenv("DBCONNSTRING"))
	if err != nil {
		log.Fatal("Error when connecting to db: ", err)
	}
	defer db.Close(context.Background())

	repo := &repository{db}
	service := &service{repo}
	handler := &handler{service}

	http.HandleFunc("/crudMonkey/", MakeHandler(handler.getCrudMonkeyByIdHandler))
	http.HandleFunc("POST /crudMonkey", MakeHandler(handler.createCrudMonkeyHandler))
	http.HandleFunc("/crudMonkey", MakeHandler(handler.getCrudMonkeysHandler))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
