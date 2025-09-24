package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/charithKalhara/hospital-management-restapi/config"
	"github.com/charithKalhara/hospital-management-restapi/internal/models"
)

// JWTProtected ensures the request has a valid JWT token and sets user context
func JWTProtected(cfg config.AppConfig) fiber.Handler {
    return func(c *fiber.Ctx) error {
        auth := c.Get("Authorization")
        if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing token"})
        }
        tokenStr := strings.TrimPrefix(auth, "Bearer ")
        token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
            if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
                return nil, fiber.ErrUnauthorized
            }
            return []byte(cfg.JWTSecret), nil
        })
        if err != nil || !token.Valid {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
        }
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token claims"})
        }
        c.Locals("userId", claims["sub"])
        c.Locals("userRole", models.UserRole(claims["role"].(string)))
        c.Locals("userEmail", claims["email"])
        return c.Next()
    }
}

// RequireRoles allows only specified roles to access the route
func RequireRoles(roles ...models.UserRole) fiber.Handler {
    allowed := map[models.UserRole]struct{}{}
    for _, r := range roles {
        allowed[r] = struct{}{}
    }
    return func(c *fiber.Ctx) error {
        role, _ := c.Locals("userRole").(models.UserRole)
        if _, ok := allowed[role]; !ok {
            return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
        }
        return c.Next()
    }
}


