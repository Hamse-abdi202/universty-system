package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Base struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (b *Base) BeforeCreate(_ *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

type User struct {
	Base
	Email        string `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Password     string `gorm:"size:255;not null" json:"-"`
	FirstName    string `gorm:"size:100;not null" json:"firstName"`
	LastName     string `gorm:"size:100;not null" json:"lastName"`
	Role         string `gorm:"size:30;not null;index" json:"role"`
	Active       bool   `gorm:"default:true" json:"active"`
	RefreshToken string `gorm:"size:512" json:"-"`
}

type Student struct {
	Base
	UserID        uuid.UUID `gorm:"type:uuid;uniqueIndex" json:"userId"`
	User          User      `gorm:"constraint:OnDelete:CASCADE" json:"user"`
	StudentNumber string    `gorm:"size:30;uniqueIndex;not null" json:"studentNumber"`
	ProgramID     uuid.UUID `gorm:"type:uuid;index" json:"programId"`
	Status        string    `gorm:"size:20;not null;default:'ACTIVE'" json:"status"`
	Phone         string    `gorm:"size:30" json:"phone"`
	Address       string    `gorm:"type:text" json:"address"`
}

type Faculty struct {
	Base
	Name string `gorm:"size:150;uniqueIndex;not null" json:"name"`
	Code string `gorm:"size:20;uniqueIndex;not null" json:"code"`
}

type Department struct {
	Base
	Name      string    `gorm:"size:150;not null" json:"name"`
	Code      string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	FacultyID uuid.UUID `gorm:"type:uuid;index" json:"facultyId"`
	Faculty   Faculty   `json:"faculty"`
}

type Program struct {
	Base
	Name         string    `gorm:"size:150;not null" json:"name"`
	Code         string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	DepartmentID uuid.UUID `gorm:"type:uuid;index" json:"departmentId"`
	DegreeType   string    `gorm:"size:50" json:"degreeType"`
}

type Course struct {
	Base
	Code         string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"size:150;not null" json:"name"`
	Credits      int       `gorm:"not null" json:"credits"`
	DepartmentID uuid.UUID `gorm:"type:uuid;index" json:"departmentId"`
	Description  string    `gorm:"type:text" json:"description"`
}

type Enrollment struct {
	Base
	StudentID uuid.UUID `gorm:"type:uuid;index;uniqueIndex:idx_student_course" json:"studentId"`
	CourseID  uuid.UUID `gorm:"type:uuid;index;uniqueIndex:idx_student_course" json:"courseId"`
	Semester  string    `gorm:"size:30;not null" json:"semester"`
	Status    string    `gorm:"size:20;not null;default:'PENDING'" json:"status"`
	Grade     string    `gorm:"size:5" json:"grade"`
	Marks     *float64  `json:"marks"`
}

type Lecturer struct {
	Base
	UserID         uuid.UUID `gorm:"type:uuid;uniqueIndex" json:"userId"`
	StaffNumber    string    `gorm:"size:30;uniqueIndex;not null" json:"staffNumber"`
	DepartmentID   uuid.UUID `gorm:"type:uuid;index" json:"departmentId"`
	EmploymentType string    `gorm:"size:30" json:"employmentType"`
}

type AcademicYear struct {
	Base
	Name      string    `gorm:"size:30;uniqueIndex;not null" json:"name"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
	Active    bool      `gorm:"default:false" json:"active"`
}

type Semester struct {
	Base
	Name           string    `gorm:"size:30;not null" json:"name"`
	AcademicYearID uuid.UUID `gorm:"type:uuid;index" json:"academicYearId"`
	StartDate      time.Time `json:"startDate"`
	EndDate        time.Time `json:"endDate"`
	Active         bool      `gorm:"default:false" json:"active"`
}

type Attendance struct {
	Base
	StudentID uuid.UUID `gorm:"type:uuid;index" json:"studentId"`
	CourseID  uuid.UUID `gorm:"type:uuid;index" json:"courseId"`
	Date      time.Time `json:"date"`
	Status    string    `gorm:"size:15;not null" json:"status"`
}

type FeeInvoice struct {
	Base
	StudentID   uuid.UUID `gorm:"type:uuid;index" json:"studentId"`
	Amount      float64   `gorm:"not null" json:"amount"`
	DueDate     time.Time `json:"dueDate"`
	Status      string    `gorm:"size:15;not null;default:'PENDING'" json:"status"`
	Description string    `gorm:"size:255" json:"description"`
}

type Payment struct {
	Base
	StudentID uuid.UUID  `gorm:"type:uuid;index" json:"studentId"`
	InvoiceID *uuid.UUID `gorm:"type:uuid;index" json:"invoiceId"`
	Amount    float64    `gorm:"not null" json:"amount"`
	Method    string     `gorm:"size:30" json:"method"`
	Status    string     `gorm:"size:15;not null" json:"status"`
	Reference string     `gorm:"size:100;uniqueIndex" json:"reference"`
}

type Book struct {
	Base
	ISBN      string `gorm:"size:30;uniqueIndex" json:"isbn"`
	Title     string `gorm:"size:255;not null" json:"title"`
	Author    string `gorm:"size:255" json:"author"`
	Category  string `gorm:"size:100" json:"category"`
	Quantity  int    `gorm:"not null" json:"quantity"`
	Available int    `gorm:"not null" json:"available"`
}

type Announcement struct {
	Base
	Title     string `gorm:"size:255;not null" json:"title"`
	Content   string `gorm:"type:text;not null" json:"content"`
	Audience  string `gorm:"size:30" json:"audience"`
	Published bool   `gorm:"default:true" json:"published"`
}
