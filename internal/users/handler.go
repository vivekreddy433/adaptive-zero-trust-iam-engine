package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/auth"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/db"
)

var Users = []User{}

func Signup(c *gin.Context) {
	var newUser User

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := auth.HashPassword(newUser.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	newUser.Role = "USER"

	err = db.DB.QueryRow(
		"INSERT INTO users (email, password, role) VALUES ($1, $2, $3) RETURNING id",
		newUser.Email,
		hashedPassword,
		newUser.Role,
	).Scan(&newUser.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	newUser.Password = hashedPassword

	c.JSON(http.StatusOK, gin.H{
		"message": "User created successfully",
		"user":    newUser,
	})
}

// 🔥 ADD THIS FUNCTION
func Login(c *gin.Context) {
	var loginRequest User
	var storedUser User

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.DB.QueryRow(
		"SELECT id, email, password, role FROM users WHERE email = $1",
		loginRequest.Email,
	).Scan(&storedUser.ID, &storedUser.Email, &storedUser.Password, &storedUser.Role)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if !auth.CheckPassword(storedUser.Password, loginRequest.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	token, err := auth.GenerateToken(storedUser.ID, storedUser.Email, storedUser.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}
func Profile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Protected profile access granted",
		"user_id": c.GetString("user_id"),
		"email":   c.GetString("email"),
		"role":    c.GetString("role"),
	})
}
func AdminDashboard(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Admin dashboard access granted",
		"user_id": c.GetString("user_id"),
		"email":   c.GetString("email"),
		"role":    c.GetString("role"),
	})
}
func AdminSignup(c *gin.Context) {
	var newUser User

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := auth.HashPassword(newUser.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	newUser.Role = "ADMIN"

	err = db.DB.QueryRow(
		"INSERT INTO users (email, password, role) VALUES ($1, $2, $3) RETURNING id",
		newUser.Email,
		hashedPassword,
		newUser.Role,
	).Scan(&newUser.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create admin user"})
		return
	}

	newUser.Password = hashedPassword

	c.JSON(http.StatusOK, gin.H{
		"message": "Admin user created successfully",
		"user":    newUser,
	})
}
