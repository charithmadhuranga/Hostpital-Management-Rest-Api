package routes

import (
	"github.com/gofiber/fiber/v2"
	swagger "github.com/gofiber/swagger"

	"github.com/charithKalhara/hospital-management-restapi/config"
	_ "github.com/charithKalhara/hospital-management-restapi/docs" // swagger docs
	"github.com/charithKalhara/hospital-management-restapi/internal/controllers"
	"github.com/charithKalhara/hospital-management-restapi/internal/middleware"
)

// Register registers all routes on the provided Fiber app
func Register(app *fiber.App, cfg config.AppConfig) {
    // Swagger UI
    app.Get("/swagger/*", swagger.HandlerDefault)

    api := app.Group("/api")
    v1 := api.Group("/v1")

    // Auth
    v1.Post("/auth/register", controllers.Register(cfg))
    v1.Post("/auth/login", controllers.Login(cfg))

    // Users (admin only)
    users := v1.Group("/users", middleware.JWTProtected(cfg), middleware.RequireRoles("admin"))
    users.Get("/", controllers.ListUsers)
    users.Post("/", controllers.CreateUser)
    users.Get(":id", controllers.GetUser)
    users.Put(":id", controllers.UpdateUser)
    users.Delete(":id", controllers.DeleteUser)

    // Patients
    patients := v1.Group("/patients", middleware.JWTProtected(cfg))
    patients.Get("/", controllers.ListPatients)
    patients.Post("/", controllers.CreatePatient)
    patients.Get(":id", controllers.GetPatient)
    patients.Put(":id", controllers.UpdatePatient)
    patients.Delete(":id", controllers.DeletePatient)

    // Doctors
    doctors := v1.Group("/doctors", middleware.JWTProtected(cfg))
    doctors.Get("/", controllers.ListDoctors)
    doctors.Post("/", controllers.CreateDoctor)
    doctors.Get(":id", controllers.GetDoctor)
    doctors.Put(":id", controllers.UpdateDoctor)
    doctors.Delete(":id", controllers.DeleteDoctor)

    // Appointments
    appointments := v1.Group("/appointments", middleware.JWTProtected(cfg))
    appointments.Get("/", controllers.ListAppointments)
    appointments.Post("/", controllers.CreateAppointment)
    appointments.Get(":id", controllers.GetAppointment)
    appointments.Put(":id", controllers.UpdateAppointment)
    appointments.Delete(":id", controllers.DeleteAppointment)
}


