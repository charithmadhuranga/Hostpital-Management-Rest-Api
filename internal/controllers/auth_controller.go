package controllers

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/charithKalhara/hospital-management-restapi/config"
	"github.com/charithKalhara/hospital-management-restapi/internal/database"
	"github.com/charithKalhara/hospital-management-restapi/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type RegisterRequest struct {
    Email    string         `json:"email"`
    FullName string         `json:"fullName"`
    Password string         `json:"password"`
    Role     models.UserRole `json:"role"`
}

// Register creates a new user
// @Summary Register a new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param data body RegisterRequest true "User info"
// @Success 201 {object} models.User
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/auth/register [post]
func Register(cfg config.AppConfig) fiber.Handler {
    return func(c *fiber.Ctx) error {
        var req RegisterRequest
        if err := c.BodyParser(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
        }

        if req.Email == "" || req.Password == "" || req.FullName == "" {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing fields"})
        }
        if req.Role == "" {
            req.Role = models.RoleStaff
        }

        db := database.GetDB()
        var existing models.User
        if err := db.Where("email = ?", req.Email).First(&existing).Error; err == nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email already in use"})
        }

        user := models.User{Email: req.Email, FullName: req.FullName, Role: req.Role}
        if err := user.SetPassword(req.Password); err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not set password"})
        }
        if err := db.Create(&user).Error; err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create user"})
        }
        return c.Status(fiber.StatusCreated).JSON(user)
    }
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Token string      `json:"token"`
    User  models.User `json:"user"`
}

// Login authenticates a user and returns a JWT token
// @Summary Login and obtain JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param data body LoginRequest true "Credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/auth/login [post]
func Login(cfg config.AppConfig) fiber.Handler {
    return func(c *fiber.Ctx) error {
        var req LoginRequest
        if err := c.BodyParser(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
        }
        db := database.GetDB()
        var user models.User
        if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
            if err == gorm.ErrRecordNotFound {
                return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
            }
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "server error"})
        }
        if !user.CheckPassword(req.Password) {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
        }

        claims := jwt.MapClaims{
            "sub":  user.ID,
            "email": user.Email,
            "role":  user.Role,
            "exp":  time.Now().Add(cfg.TokenTTL).Unix(),
            "iat":  time.Now().Unix(),
        }
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        signed, err := token.SignedString([]byte(cfg.JWTSecret))
        if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not sign token"})
        }
        user.PasswordHash = ""
        return c.JSON(LoginResponse{Token: signed, User: user})
    }
}


