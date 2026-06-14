package repository

import (
	"database/sql"
	"time"

	"github.com/KD4-80165/url-shortener/config"
	"github.com/KD4-80165/url-shortener/internal/model"
)

func CreateUser(email, hashedPassword string) (int64, error) {
	result, err := config.DB.Exec(
		"INSERT INTO users(email,password) VALUES (?, ?)",
		email, hashedPassword,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserByEmail(email string) (*model.User, error) {
	user := &model.User{}
	err := config.DB.QueryRow(
		"SELECT id, email, password, created_at FROM users WHERE email = ?",
		email).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func CreateURL(userID *int64, longURL, shortCode string, expiresAt *time.Time) (int64, error) {
	result, err := config.DB.Exec(
		"INSERT INTO urls (user_id, long_url, short_code, expires_at) VALUES (?, ?, ?, ?)",
		userID, longURL, shortCode, expiresAt,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetURLByShortCode(shortCode string) (*model.URL, error) {
	url := &model.URL{}
	err := config.DB.QueryRow(
		"SELECT id, user_id, long_url, short_code, expires_at, created_at FROM urls WHERE short_code = ?",
		shortCode,
	).Scan(&url.ID, &url.UserID, &url.LongURL, &url.ShortCode, &url.ExpiresAt, &url.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return url, nil
}

func GetURLsByUserID(userID int64) ([]model.URL, error) {
	rows, err := config.DB.Query(
		"SELECT id, user_id, long_url, short_code, expires_at, created_at FROM urls WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []model.URL
	for rows.Next() {
		var url model.URL
		err := rows.Scan(&url.ID, &url.UserID, &url.LongURL, &url.ShortCode, &url.ExpiresAt, &url.CreatedAt)
		if err != nil {
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, nil
}

func DeleteURL(shortCode string, userID int64) error {
	_, err := config.DB.Exec(
		"DELETE FROM urls WHERE short_code = ? AND user_id = ?",
		shortCode, userID,
	)
	return err
}

func RecordClick(urlID int64, ip, userAgent string) error {
	_, err := config.DB.Exec(
		"INSERT INTO clicks (url_id, ip_address, user_agent) VALUES (?, ?, ?)",
		urlID, ip, userAgent,
	)
	return err
}

func GetClickCount(urlID int64) (int, error) {
	var count int
	err := config.DB.QueryRow(
		"SELECT COUNT(*) FROM clicks WHERE url_id = ?",
		urlID,
	).Scan(&count)
	return count, err
}
