package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Initdb() {
	var err error
	DB, err = sql.Open("sqlite3", "logistic.db")
	if err != nil {
		panic("Could not create database")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	signUp()
	post()
}

func signUp() {
	query := `
	CREATE TABLE IF NOT EXISTS sign_up(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE, 
		password TEXT NOT NULL
	)
	`
	_, err := DB.Exec(query)
	if err != nil {
		panic("Could not create data table")
	}
}

func post() {
	query := `
	CREATE TABLE IF NOT EXISTS post(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		vehicle TEXT NOT NULL,
		from_location TEXT NOT NULL,
		to_location TEXT NOT NULL,
		username TEXT,
		FOREIGN KEY(username) REFERENCES sign_up(username)
	)
	`

	_, err := DB.Exec(query)
	if err != nil {
		panic("Could not create post table")
	}
}
