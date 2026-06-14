package service

import (
	"errors"
	"time"

	"github.com/KD4-80165/url-shortener/internal/cache"
	"github.com/KD4-80165/url-shortener/internal/model"
	"github.com/KD4-80165/url-shortener/internal/repository"
	"github.com/KD4-80165/url-shortener/pkg/utils"
	"golang.org/x/crypto/bcrypt"
)

func Register(email, password string) error {
	existing, err := repository.GetUserByEmail(email)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = repository.CreateUser(email, string(hashed))
	return err
}

func Login(email, password string) (*model.User, error) {
	user, err := repository.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid email or password")
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

func ShortenURL(userID *int64, longURL, customCode string, expiresAt *time.Time) (*model.URL, error) {
	shortCode := customCode
	if shortCode == "" {
		code, err := utils.GenerateShortCode()
		if err != nil {
			return nil, err
		}
		shortCode = code
	}
	existing, err := repository.GetURLByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("short code already taken")
	}
	id, err := repository.CreateURL(userID, longURL, shortCode, expiresAt)
	if err != nil {
		return nil, err
	}
	ttl := 24 * time.Hour
	if expiresAt != nil {
		ttl = time.Until(*expiresAt)
	}
	cache.SetURL(shortCode, longURL, ttl)

	return &model.URL{
		ID:        id,
		UserID:    userID,
		LongURL:   longURL,
		ShortCode: shortCode,
		ExpiresAt: expiresAt,
	}, nil
}

func GetLongURL(shortCode string) (string, error) {
	longURL, err := cache.GetURL(shortCode)
	if err == nil {
		return longURL, nil
	}

	url, err := repository.GetURLByShortCode(shortCode)
	if err != nil {
		return "", err
	}
	if url == nil {
		return "", errors.New("url not found")
	}

	if url.ExpiresAt != nil && time.Now().After(*url.ExpiresAt) {
		return "", errors.New("url has expired")
	}

	ttl := 24 * time.Hour
	if url.ExpiresAt != nil {
		ttl = time.Until(*url.ExpiresAt)
	}
	cache.SetURL(shortCode, url.LongURL, ttl)

	return url.LongURL, nil
}

func GetURLByShortCode(shortCode string) (*model.URL, error) {
	return repository.GetURLByShortCode(shortCode)
}

func DeleteURL(shortCode string, userID int64) error {
	err := repository.DeleteURL(shortCode, userID)
	if err != nil {
		return err
	}
	cache.DeleteURL(shortCode)
	return nil
}

func GetMyURLs(userID int64) ([]model.URL, error) {
	return repository.GetURLsByUserID(userID)
}

func RecordClick(urlID int64, ip, userAgent string) {
	repository.RecordClick(urlID, ip, userAgent)
}

func GetStats(shortCode string, userID int64) (int, error) {
	url, err := repository.GetURLByShortCode(shortCode)
	if err != nil {
		return 0, err
	}
	if url == nil {
		return 0, errors.New("url not found")
	}
	return repository.GetClickCount(url.ID)
}
