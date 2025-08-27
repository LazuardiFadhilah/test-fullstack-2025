package main

import (
	"fmt"
	"log"
	"math"

	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func faktorial(n int) float64 {
	if n == 0 {
		return 1.0
	}
	result := 1.0
	for i := 1; i <= n; i++ {
		result *= float64(i)
	}
	return result
}

func factorialIterative(n int) int {
	facN := faktorial(n)

	pangkatDuaN := math.Pow(2, float64(n))

	dividen := facN / pangkatDuaN

	return int(math.Ceil((dividen)))
}

var ctx = context.Background()

type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var rdb *redis.Client

func sha1Hash(input string) string {
	hasher := sha1.New()
	hasher.Write([]byte(input))
	return hex.EncodeToString(hasher.Sum(nil))
}

func main() {
	angka := 5
	hasil := factorialIterative(angka)
	fmt.Printf("Hasil faktorial iteratif dari %d adalah: %d\n", angka, hasil)

	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	app := fiber.New()

	app.Post("/login", func(c *fiber.Ctx) error {
		var loginReq LoginRequest
		if err := c.BodyParser(&loginReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request",
			})
		}

		userData, err := rdb.Get(ctx, "login_"+loginReq.Username).Result()
		if err == redis.Nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "User not found",
			})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error",
			})
		}

		var user User
		if err := json.Unmarshal([]byte(userData), &user); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error",
			})
		}

		hashedPassword := sha1Hash(loginReq.Password)
		if user.Password != hashedPassword {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid credentials",
			})
		}

		return c.JSON(fiber.Map{
			"message": "Login successful",
			"user": fiber.Map{
				"name":  user.Realname,
				"email": user.Email,
			},
		})
	})
	log.Fatal(app.Listen(":3000"))
}
