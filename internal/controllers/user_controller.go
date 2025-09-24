package controllers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/charithKalhara/hospital-management-restapi/internal/database"
	"github.com/charithKalhara/hospital-management-restapi/internal/models"
)

type CreateUserRequest struct {
    Email    string           `json:"email"`
    FullName string           `json:"fullName"`
    Password string           `json:"password"`
    Role     models.UserRole  `json:"role"`
}

// ListUsers godoc
// @Summary List users
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.User
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/users [get]
func ListUsers(c *fiber.Ctx) error {
    db := database.GetDB()
    var users []models.User
    if err := db.Find(&users).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not fetch users"})
    }
    for i := range users {
        users[i].PasswordHash = ""
    }
    return c.JSON(users)
}

// CreateUser godoc
// @Summary Create a user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param data body CreateUserRequest true "User info"
// @Success 201 {object} models.User
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/users [post]
func CreateUser(c *fiber.Ctx) error {
    var req CreateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    if req.Email == "" || req.Password == "" || req.FullName == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing fields"})
    }
    if req.Role == "" {
        req.Role = models.RoleStaff
    }
    user := models.User{Email: req.Email, FullName: req.FullName, Role: req.Role}
    if err := user.SetPassword(req.Password); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not set password"})
    }
    db := database.GetDB()
    if err := db.Create(&user).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create user"})
    }
    user.PasswordHash = ""
    return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser godoc
// @Summary Get a user by ID
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {object} controllers.ErrorResponse
// @Router /api/v1/users/{id} [get]
func GetUser(c *fiber.Ctx) error {
    db := database.GetDB()
    var user models.User
    if err := db.First(&user, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
    }
    user.PasswordHash = ""
    return c.JSON(user)
}

// UpdateUser godoc
// @Summary Update a user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param data body CreateUserRequest true "User info"
// @Success 200 {object} models.User
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 404 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/users/{id} [put]
func UpdateUser(c *fiber.Ctx) error {
    db := database.GetDB()
    var user models.User
    if err := db.First(&user, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
    }
    var req CreateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    if req.Email != "" {
        user.Email = req.Email
    }
    if req.FullName != "" {
        user.FullName = req.FullName
    }
    if req.Role != "" {
        user.Role = req.Role
    }
    if req.Password != "" {
        if err := user.SetPassword(req.Password); err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not set password"})
        }
    }
    if err := db.Save(&user).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update user"})
    }
    user.PasswordHash = ""
    return c.JSON(user)
}

// DeleteUser godoc
// @Summary Delete a user
// @Tags Users
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 204 {string} string "deleted"
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/users/{id} [delete]
func DeleteUser(c *fiber.Ctx) error {
    db := database.GetDB()
    if err := db.Delete(&models.User{}, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete user"})
    }
    return c.SendStatus(fiber.StatusNoContent)
}


