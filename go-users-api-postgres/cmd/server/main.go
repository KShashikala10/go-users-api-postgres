package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

type User struct {
	ID   int       `json:"id"`
	Name string    `json:"name"`
	DOB  time.Time `json:"dob"`
	Age  int       `json:"age"`
}

func calculateAge(dob time.Time) int {
	today := time.Now()
	age := today.Year() - dob.Year()

	if today.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:Muthu@0608@localhost:5432/usersdb?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := fiber.New()

	// Home route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Go Users API running")
	})

	// Create User
	app.Post("/users", func(c *fiber.Ctx) error {
		var user User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
		}

		query := `INSERT INTO users (name, dob) VALUES ($1, $2) RETURNING id`
		err := db.QueryRow(query, user.Name, user.DOB).Scan(&user.ID)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		user.Age = calculateAge(user.DOB)
		return c.Status(201).JSON(user)
	})

	// Get all users
	app.Get("/users", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT id, name, dob FROM users")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		users := []User{}
		for rows.Next() {
			var u User
			err := rows.Scan(&u.ID, &u.Name, &u.DOB)
			if err != nil {
				continue
			}
			u.Age = calculateAge(u.DOB)
			users = append(users, u)
		}

		return c.JSON(users)
	})

	// Get user by ID
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		var u User
		query := `SELECT id, name, dob FROM users WHERE id = $1`
		err := db.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.DOB)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}

		u.Age = calculateAge(u.DOB)
		return c.JSON(u)
	})

	// Update user
	app.Put("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		var user User
		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
		}

		query := `UPDATE users SET name = $1, dob = $2 WHERE id = $3`
		_, err := db.Exec(query, user.Name, user.DOB, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		user.ID = 1
		user.Age = calculateAge(user.DOB)
		return c.JSON(user)
	})

	// Delete user
	app.Delete("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		query := `DELETE FROM users WHERE id = $1`
		_, err := db.Exec(query, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.SendStatus(204)
	})

	log.Println("Server running on :3000")
	app.Listen(":3000")
}
