package handler

import (
	"net/http"
	"time"

	"github.com/KD4-80165/url-shortener/internal/service"
	"github.com/KD4-80165/url-shortener/pkg/utils"
	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type ShortenRequest struct {
	LongURL    string  `json:"long_url" binding:"required"`
	CustomCode string  `json:"custom_code"`
	ExpiresAt  *string `json:"expires_at"`
}

func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	err := service.Register(req.Email, req.Password)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusCreated, "registered successfully", nil)
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := service.Login(req.Email, req.Password)
	if err != nil {
		utils.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to generate token")
		return
	}
	utils.Success(c, http.StatusOK, "login successful", gin.H{
		"token": token,
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
		},
	})
}

func ShortenURL(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	var userID *int64
	if id, exists := c.Get("userID"); exists {
		uid := id.(int64)
		userID = &uid
	}
	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "invalid expires_at format, use RFC3339")
			return
		}
		expiresAt = &t
	}

	url, err := service.ShortenURL(userID, req.LongURL, req.CustomCode, expiresAt)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusCreated, "url shortened successfully", gin.H{
		"short_url":  c.Request.Host + "/" + url.ShortCode,
		"short_code": url.ShortCode,
		"long_url":   url.LongURL,
		"expires_at": url.ExpiresAt,
	})
}

func Redirect(c *gin.Context) {
	shortCode := c.Param("code")

	longURL, err := service.GetLongURL(shortCode)
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}

	url, _ := service.GetURLByShortCode(shortCode)
	if url != nil {
		go service.RecordClick(url.ID, c.ClientIP(), c.Request.UserAgent())
	}
	c.Redirect(http.StatusFound, longURL)
}

func GetMyURLs(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	urls, err := service.GetMyURLs(userID)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to fetch urls")
		return
	}
	utils.Success(c, http.StatusOK, "urls fetched successfully", urls)
}

func DeleteURL(c *gin.Context) {
	shortCode := c.Param("code")
	userID := c.MustGet("userID").(int64)

	err := service.DeleteURL(shortCode, userID)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "failed to delete url")
		return
	}
	utils.Success(c, http.StatusOK, "url deleted successfully", nil)
}

func GetStats(c *gin.Context) {
	shortCode := c.Param("code")
	userID := c.MustGet("userID").(int64)

	count, err := service.GetStats(shortCode, userID)
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}

	utils.Success(c, http.StatusOK, "stats fetched successfully", gin.H{
		"short_code":   shortCode,
		"total_clicks": count,
	})
}
