package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"io"
	"net/http"
	"strings"
	"stugo/internal/config"
	"stugo/internal/domain"
	"stugo/internal/repository"
	"stugo/internal/valkey"
	"stugo/pkg/utils/random"
)

type AuthService struct {
	vk             *valkey.Valkey
	userRepo       *repository.UserRepo
	googleProvider *oauth2.Config
}

func NewAuthService(userRepo *repository.UserRepo, vk *valkey.Valkey, config *config.GoogleOauth) *AuthService {
	var googleProvider = &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURL:  config.RedirectURI,
		Scopes:       config.Scope,
		Endpoint:     google.Endpoint,
	}

	return &AuthService{
		userRepo:       userRepo,
		vk:             vk,
		googleProvider: googleProvider,
	}
}

func (s *AuthService) GoogleLogin() (*string, *string, error) {
	state, err := random.GenerateID(32)

	if err != nil {
		return nil, nil, err
	}

	url := s.googleProvider.AuthCodeURL(state)

	return &state, &url, nil
}

func (s *AuthService) GoogleCallback(ctx context.Context, code string) (*domain.AuthGoogleUser, error) {

	token, err := s.googleProvider.Exchange(ctx, code)

	if err != nil {
		return nil, err
	}

	client := s.googleProvider.Client(ctx, token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {

		return nil, err
	}

	var user domain.AuthGoogleUser

	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *AuthService) ValidateUser(ctx context.Context, email string) (*domain.User, error) {
	at := strings.LastIndex(email, "@")

	if at <= 0 || at == len(email)-1 {
		return nil, nil
	}

	userId := email[:at]
	host := strings.ToLower(email[at+1:])

	if host != "nptu.edu.tw" {
		user, err := s.userRepo.FindUserByEmail(ctx, email)

		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}

		return user, nil
	}

	user, err := s.userRepo.FindUserById(ctx, domain.UserId(userId))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
