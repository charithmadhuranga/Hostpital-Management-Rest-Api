package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserRole string

const (
    RoleAdmin  UserRole = "admin"
    RoleDoctor UserRole = "doctor"
    RoleStaff  UserRole = "staff"
)

type User struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"createdAt"`
    UpdatedAt time.Time      `json:"updatedAt"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    Email        string   `gorm:"uniqueIndex;size:255;not null" json:"email"`
    FullName     string   `gorm:"size:255;not null" json:"fullName"`
    PasswordHash string   `gorm:"size:255;not null" json:"-"`
    Role         UserRole `gorm:"size:32;not null;default:staff" json:"role"`
}

func (u *User) SetPassword(password string) error {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    u.PasswordHash = string(hash)
    return nil
}

func (u *User) CheckPassword(password string) bool {
    return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

type Patient struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"createdAt"`
    UpdatedAt time.Time      `json:"updatedAt"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    FirstName string    `gorm:"size:100;not null" json:"firstName"`
    LastName  string    `gorm:"size:100;not null" json:"lastName"`
    DOB       time.Time `json:"dob"`
    Gender    string    `gorm:"size:16" json:"gender"`
    Phone     string    `gorm:"size:32" json:"phone"`
    Address   string    `gorm:"size:255" json:"address"`
}

type Doctor struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"createdAt"`
    UpdatedAt time.Time      `json:"updatedAt"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    FirstName  string `gorm:"size:100;not null" json:"firstName"`
    LastName   string `gorm:"size:100;not null" json:"lastName"`
    Specialty  string `gorm:"size:100" json:"specialty"`
    ContactNo  string `gorm:"size:32" json:"contactNo"`
    RoomNumber string `gorm:"size:32" json:"roomNumber"`
}

type AppointmentStatus string

const (
    AppointmentScheduled AppointmentStatus = "scheduled"
    AppointmentCompleted AppointmentStatus = "completed"
    AppointmentCancelled AppointmentStatus = "cancelled"
)

type Appointment struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"createdAt"`
    UpdatedAt time.Time      `json:"updatedAt"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    PatientID  uint              `gorm:"not null" json:"patientId"`
    Patient    Patient           `json:"patient"`
    DoctorID   uint              `gorm:"not null" json:"doctorId"`
    Doctor     Doctor            `json:"doctor"`
    StartTime  time.Time         `gorm:"not null" json:"startTime"`
    EndTime    time.Time         `gorm:"not null" json:"endTime"`
    Notes      string            `gorm:"size:500" json:"notes"`
    Status     AppointmentStatus `gorm:"size:32;not null;default:scheduled" json:"status"`
}


