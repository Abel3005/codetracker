package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/codetracker/server/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser inserts a new user with a hashed password and generated API key.
func CreateUser(db DBTX, req models.RegisterRequest, bcryptCost int) (*models.User, error) {
	if bcryptCost < 4 || bcryptCost > 31 {
		bcryptCost = bcrypt.DefaultCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("generate api key: %w", err)
	}

	id := uuid.New().String()
	var user models.User
	err = db.QueryRow(
		`INSERT INTO users (id, username, email, password_hash, api_key)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, username, email, password_hash, api_key, created_at`,
		id, req.Username, req.Email, string(hash), apiKey,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.APIKey, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	return &user, nil
}

// AuthenticateUser verifies username/password and returns the user.
func AuthenticateUser(db DBTX, username, password string) (*models.User, error) {
	var user models.User
	err := db.QueryRow(
		`SELECT id, username, email, password_hash, api_key, created_at
		 FROM users WHERE username = $1`,
		username,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.APIKey, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	return &user, nil
}

// FindUserByAPIKey looks up a user by their API key.
func FindUserByAPIKey(db DBTX, apiKey string) (*models.User, error) {
	var user models.User
	err := db.QueryRow(
		`SELECT id, username, email, password_hash, api_key, created_at
		 FROM users WHERE api_key = $1`,
		apiKey,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.APIKey, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query user by api key: %w", err)
	}

	return &user, nil
}

func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
