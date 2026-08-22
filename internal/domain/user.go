package domain

import (
	"time"
)

type (
	UserId        string
	UserGender    string
	UserEducation string
	UserType      string
)

const (
	UserTypeStudent UserType = "STUDENT"
	UserTypeTeacher UserType = "TEACHER"
	UserTypeStaff   UserType = "STAFF"
	UserTypeAdmin   UserType = "ADMIN"
	UserTypeSuper   UserType = "SUPER"
)

const (
	UserEducationBBE UserEducation = "BBE"
	UserEducationCBE UserEducation = "CBE"
	UserEducationPBE UserEducation = "PBE"
)

const (
	UserGenderMale    UserGender = "MALE"
	UserGenderFemale  UserGender = "FEMALE"
	UserGenderOther   UserGender = "OTHER"
	UserGenderUnknown UserGender = "UNKNOWN"
)

type User struct {
	UserId    UserId         `json:"user_id"`
	Email     string         `json:"email"`
	Name      string         `json:"name"`
	Birthday  *time.Time     `json:"birthday"`
	Phone     *string        `json:"phone"`
	Address   *string        `json:"address"`
	Gender    UserGender     `json:"gender"`
	Graduated bool           `json:"graduated"`
	Education *UserEducation `json:"education"`
	Grade     *uint16        `json:"grade"`
	Type      UserType       `json:"type"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	UserId    UserId         `json:"user_id" binding:"required,max=20"`
	Email     string         `json:"email" binding:"required,email,max=256"`
	Name      string         `json:"name" binding:"required,max=50"`
	Birthday  *string        `json:"birthday" binding:"omitempty,datetime=2006-01-02"`
	Phone     *string        `json:"phone" binding:"omitempty,number,max=10"`
	Address   *string        `json:"address" binding:"omitempty,max=120"`
	Gender    UserGender     `json:"gender" binding:"required,oneof=MALE FEMALE OTHER UNKNOWN"`
	Graduated bool           `json:"graduated"`
	Education *UserEducation `json:"education" binding:"omitempty,oneof=BBE CBE PBE"`
	Grade     *uint16        `json:"grade" binding:"omitempty,min=1"`
	Type      UserType       `json:"type" binding:"required,oneof=STUDENT TEACHER STAFF ADMIN SUPER"`
}
