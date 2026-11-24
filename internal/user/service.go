package user

import (
	"authenticationProject/internal/auth"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo      *Repo
	JwtSecret string
}

func NewUserService(repo *Repo, jwtSecret string) *Service {
	return &Service{
		Repo:      repo,
		JwtSecret: jwtSecret,
	}
}

type RegisterUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token string     `json:"token"`
	User  PublicUser `json:"user"`
}

type LoginUser struct {
	Email    string `email:"email"`
	Password string `password:"password"`
}

func (s *Service) RegisterUser(ctx context.Context, newUser RegisterUser) (AuthResult, error) {
	email := strings.TrimSpace(newUser.Email)
	pass := strings.TrimSpace(newUser.Password)
	if email == "" || pass == "" {
		return AuthResult{}, fmt.Errorf("email or password is empty")
	}
	if len(pass) < 6 {
		return AuthResult{}, fmt.Errorf("password is too short")
	}
	_, err := s.Repo.FindUserByEmail(ctx, email)
	if err == nil {
		return AuthResult{}, fmt.Errorf("user with email already exists")
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return AuthResult{}, err
	}
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)

	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to hash password: %w", err)
	}
	now := time.Now().UTC()
	addUser := User{
		Email:        email,
		PassWordHash: string(hashPassword),
		Role:         "user",
		CreatedAt:    now,
		UpdateAt:     now,
	}
	createdUser, err := s.Repo.CreateUser(ctx, addUser)
	if err != nil {
		return AuthResult{}, err
	}
	token, err := auth.CreateToken(s.JwtSecret, createdUser.ID.Hex(), createdUser.Role)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		Token: token,
		User:  ToPublic(createdUser),
	}, nil
}

func (s *Service) LoginUser(cxt context.Context, usr LoginUser) (AuthResult, error) {
	email := strings.TrimSpace(usr.Email)
	pass := strings.TrimSpace(usr.Password)
	if email == "" || pass == "" {
		return AuthResult{}, fmt.Errorf("email or password is empty")
	}
	if len(pass) < 6 {
		return AuthResult{}, fmt.Errorf("password is too short")
	}
	dbUsr, err := s.Repo.FindUserByEmail(cxt, email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return AuthResult{}, errors.New("Invalid credentials ")
		}
		return AuthResult{}, fmt.Errorf("failed to find user by email: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(dbUsr.PassWordHash), []byte(pass)); err != nil {
		return AuthResult{}, errors.New("Invalid credentials or wrong password ")
	}
	tkn, err := auth.CreateToken(s.JwtSecret, dbUsr.ID.Hex(), dbUsr.Role)
	if err != nil {
		return AuthResult{}, errors.New("Failed to log you in")
	}
	return AuthResult{
		User:  ToPublic(dbUsr),
		Token: tkn,
	}, nil
}
