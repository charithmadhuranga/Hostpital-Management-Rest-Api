package controllers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/charithKalhara/hospital-management-restapi/internal/database"
	"github.com/charithKalhara/hospital-management-restapi/internal/models"
)

// Patients
// ListPatients godoc
// @Summary List patients
// @Tags Patients
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Patient
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/patients [get]
func ListPatients(c *fiber.Ctx) error {
    var items []models.Patient
    if err := database.GetDB().Find(&items).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list patients"})
    }
    return c.JSON(items)
}

// CreatePatient godoc
// @Summary Create patient
// @Tags Patients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param data body models.Patient true "Patient"
// @Success 201 {object} models.Patient
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/patients [post]
func CreatePatient(c *fiber.Ctx) error {
    var req models.Patient
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    if err := database.GetDB().Create(&req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create patient"})
    }
    return c.Status(fiber.StatusCreated).JSON(req)
}

// GetPatient godoc
// @Summary Get patient by ID
// @Tags Patients
// @Produce json
// @Security BearerAuth
// @Param id path int true "Patient ID"
// @Success 200 {object} models.Patient
// @Failure 404 {object} controllers.ErrorResponse
// @Router /api/v1/patients/{id} [get]
func GetPatient(c *fiber.Ctx) error {
    var item models.Patient
    if err := database.GetDB().First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "patient not found"})
    }
    return c.JSON(item)
}

// UpdatePatient godoc
// @Summary Update patient
// @Tags Patients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Patient ID"
// @Param data body models.Patient true "Patient"
// @Success 200 {object} models.Patient
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 404 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/patients/{id} [put]
func UpdatePatient(c *fiber.Ctx) error {
    var item models.Patient
    db := database.GetDB()
    if err := db.First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "patient not found"})
    }
    var req models.Patient
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    req.ID = item.ID
    if err := db.Model(&item).Updates(req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update patient"})
    }
    return c.JSON(item)
}

// DeletePatient godoc
// @Summary Delete patient
// @Tags Patients
// @Security BearerAuth
// @Param id path int true "Patient ID"
// @Success 204 {string} string "deleted"
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/patients/{id} [delete]
func DeletePatient(c *fiber.Ctx) error {
    if err := database.GetDB().Delete(&models.Patient{}, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete patient"})
    }
    return c.SendStatus(fiber.StatusNoContent)
}

// Doctors
// ListDoctors godoc
// @Summary List doctors
// @Tags Doctors
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Doctor
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/doctors [get]
func ListDoctors(c *fiber.Ctx) error {
    var items []models.Doctor
    if err := database.GetDB().Find(&items).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list doctors"})
    }
    return c.JSON(items)
}

// CreateDoctor godoc
// @Summary Create doctor
// @Tags Doctors
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param data body models.Doctor true "Doctor"
// @Success 201 {object} models.Doctor
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/doctors [post]
func CreateDoctor(c *fiber.Ctx) error {
    var req models.Doctor
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    if err := database.GetDB().Create(&req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create doctor"})
    }
    return c.Status(fiber.StatusCreated).JSON(req)
}

// GetDoctor godoc
// @Summary Get doctor by ID
// @Tags Doctors
// @Produce json
// @Security BearerAuth
// @Param id path int true "Doctor ID"
// @Success 200 {object} models.Doctor
// @Failure 404 {object} controllers.ErrorResponse
// @Router /api/v1/doctors/{id} [get]
func GetDoctor(c *fiber.Ctx) error {
    var item models.Doctor
    if err := database.GetDB().First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "doctor not found"})
    }
    return c.JSON(item)
}

// UpdateDoctor godoc
// @Summary Update doctor
// @Tags Doctors
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Doctor ID"
// @Param data body models.Doctor true "Doctor"
// @Success 200 {object} models.Doctor
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 404 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/doctors/{id} [put]
func UpdateDoctor(c *fiber.Ctx) error {
    var item models.Doctor
    db := database.GetDB()
    if err := db.First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "doctor not found"})
    }
    var req models.Doctor
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    req.ID = item.ID
    if err := db.Model(&item).Updates(req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update doctor"})
    }
    return c.JSON(item)
}

// DeleteDoctor godoc
// @Summary Delete doctor
// @Tags Doctors
// @Security BearerAuth
// @Param id path int true "Doctor ID"
// @Success 204 {string} string "deleted"
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/doctors/{id} [delete]
func DeleteDoctor(c *fiber.Ctx) error {
    if err := database.GetDB().Delete(&models.Doctor{}, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete doctor"})
    }
    return c.SendStatus(fiber.StatusNoContent)
}

// Appointments
// ListAppointments godoc
// @Summary List appointments
// @Tags Appointments
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Appointment
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/appointments [get]
func ListAppointments(c *fiber.Ctx) error {
    var items []models.Appointment
    if err := database.GetDB().Preload("Patient").Preload("Doctor").Find(&items).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list appointments"})
    }
    return c.JSON(items)
}

// CreateAppointment godoc
// @Summary Create appointment
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param data body models.Appointment true "Appointment"
// @Success 201 {object} models.Appointment
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/appointments [post]
func CreateAppointment(c *fiber.Ctx) error {
    var req models.Appointment
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    if err := database.GetDB().Create(&req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create appointment"})
    }
    return c.Status(fiber.StatusCreated).JSON(req)
}

// GetAppointment godoc
// @Summary Get appointment by ID
// @Tags Appointments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Success 200 {object} models.Appointment
// @Failure 404 {object} controllers.ErrorResponse
// @Router /api/v1/appointments/{id} [get]
func GetAppointment(c *fiber.Ctx) error {
    var item models.Appointment
    if err := database.GetDB().Preload("Patient").Preload("Doctor").First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "appointment not found"})
    }
    return c.JSON(item)
}

// UpdateAppointment godoc
// @Summary Update appointment
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Param data body models.Appointment true "Appointment"
// @Success 200 {object} models.Appointment
// @Failure 400 {object} controllers.ErrorResponse
// @Failure 404 {object} controllers.ErrorResponse
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/appointments/{id} [put]
func UpdateAppointment(c *fiber.Ctx) error {
    var item models.Appointment
    db := database.GetDB()
    if err := db.First(&item, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "appointment not found"})
    }
    var req models.Appointment
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
    }
    req.ID = item.ID
    if err := db.Model(&item).Updates(req).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update appointment"})
    }
    return c.JSON(item)
}

// DeleteAppointment godoc
// @Summary Delete appointment
// @Tags Appointments
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Success 204 {string} string "deleted"
// @Failure 500 {object} controllers.ErrorResponse
// @Router /api/v1/appointments/{id} [delete]
func DeleteAppointment(c *fiber.Ctx) error {
    if err := database.GetDB().Delete(&models.Appointment{}, c.Params("id")).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete appointment"})
    }
    return c.SendStatus(fiber.StatusNoContent)
}


