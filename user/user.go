package user

import (
	"errors"
	"net/mail"
	"strings"

	"example.com/logistic_management/db"
	"example.com/logistic_management/utils"
)

type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Signup struct {
	ID       int64
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (s *Signup) Sign_Up() error {
	if len(s.Username) < 6 {
		return errors.New("Username should be at least 6 characters")
	}

	if len(s.Password) < 6 {
		return errors.New("Password should be at least 6 characters")
	}

	_, err := mail.ParseAddress(s.Email)
	if err != nil {
		return errors.New("Invalid email type")
	}

	var exists int
	checkQuery := "SELECT COUNT(*) FROM sign_up WHERE username = ?"
	err = db.DB.QueryRow(checkQuery, s.Username).Scan(&exists)
	if err != nil {
		return err
	}
	if exists > 0 {
		return errors.New("Username is already taken")
	}

	query := "INSERT INTO sign_up (username, email, password) VALUES(?, ?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	hashedpass, err := utils.HashedPassword(s.Password)
	if err != nil {
		return err
	}
	res, err := stmt.Exec(s.Username, s.Email, hashedpass)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	s.ID = id
	return nil
}

func (s *Signup) Login() error {

	query := "SELECT id, username, email, password FROM sign_up"
	var args = []interface{}{}

	var isEmail bool = strings.Contains(s.Email, "@")
	if isEmail {
		query += " WHERE email = ?"
		args = append(args, s.Email)

	}
	if !isEmail {
		query += " WHERE username = ?"
		args = append(args, s.Username)
	}

	row := db.DB.QueryRow(query, args...)

	var retrievedpass string

	err := row.Scan(&s.ID, &s.Username, &s.Email, &retrievedpass)
	if err != nil {
		return err
	}
	valid := utils.CheckPassword(retrievedpass, s.Password)
	if !valid {
		return errors.New("Invalid credential")
	}
	return nil
}
