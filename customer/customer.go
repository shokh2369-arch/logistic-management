package customer

import (
	"database/sql"

	"example.com/logistic_management/db"
)

type Customer struct {
	ID       int64  `json:"id"`
	Name     string `json:"name" binding:"required"`
	Vehicle  string `json:"vehicle" binding:"required"`
	From     string `json:"from_location" binding:"required"`
	To       string `json:"to_location" binding:"required"`
	Username string `json:"username"`
}

func (c *Customer) Save() error {

	query := "INSERT INTO post (name, vehicle, from_location, to_location, username) VALUES (?, ?, ?, ?, ?)"
	res, err := db.DB.Exec(query, c.Name, c.Vehicle, c.From, c.To, c.Username)
	if err != nil {
		return err
	}
	if c.Username == "" {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = id

	return nil
}

func GetAllPosts() []Customer {
	query := "SELECT * FROM post"

	rows, err := db.DB.Query(query)
	if err != nil {
		panic("Could not find posts")
	}
	defer rows.Close()

	var customer []Customer
	for rows.Next() {
		var c Customer
		err := rows.Scan(&c.ID, &c.Name, &c.Vehicle, &c.From, &c.To)
		if err != nil {
			panic("Could not return posts")
		}

		customer = append(customer, c)
	}
	return customer
}

func GetPostById(id int64) (*Customer, error) {
	query := "SELECT id, name, vehicle, from_location, to_location, username FROM post WHERE id = ?"
	row := db.DB.QueryRow(query, id)

	var c Customer
	err := row.Scan(&c.ID, &c.Name, &c.Vehicle, &c.From, &c.To, &c.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // no row found
		}
		return nil, err
	}
	return &c, nil
}

func (c *Customer) Update() error {
	query := `
	UPDATE post
	SET name = ?, vehicle = ?, from_location = ?, to_location = ?
	WHERE id = ?
	`
	_, err := db.DB.Exec(query, c.Name, c.Vehicle, c.From, c.To, c.Username, c.ID)
	if err != nil {
		return err
	}

	return nil
}

func (c *Customer) Delete() error {
	query := "DELETE FROM post WHERE id = ?"

	_, err := db.DB.Exec(query, c.ID)
	if err != nil {
		return err
	}
	return nil
}

func GetPost(vehicle, location string) ([]Customer, error) {
	query := `SELECT id, name, vehicle, from_location, to_location, username FROM post WHERE 1=1`
	args := []interface{}{}

	if vehicle != "" {
		query += " AND LOWER(vehicle) = LOWER(?)"
		args = append(args, vehicle)
	}
	if location != "" {
		query += " AND LOWER(from_location) = LOWER(?)"
		args = append(args, location)
	}

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cust []Customer
	for rows.Next() {
		var c Customer
		err := rows.Scan(&c.ID, &c.Name, &c.Vehicle, &c.From, &c.To, &c.Username)
		if err != nil {
			return nil, err
		}
		cust = append(cust, c)
	}

	return cust, nil
}

//done
