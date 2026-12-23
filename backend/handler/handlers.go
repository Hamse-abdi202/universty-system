package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"university-system/dtos"
	"university-system/models"
	"university-system/service"
)

type API struct {
	Auth       *service.AuthService
	University *service.UniversityService
	DB         *gorm.DB
}

func (h *API) Login(c *gin.Context) {
	var input dtos.LoginRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	result, err := h.Auth.Login(input)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *API) Register(c *gin.Context) {
	var input dtos.RegisterRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	user, err := h.Auth.Register(input)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *API) Refresh(c *gin.Context) {
	var input dtos.RefreshRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	result, err := h.Auth.Refresh(input.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *API) Logout(c *gin.Context) {
	id, _ := c.Get("userId")
	if err := h.Auth.Logout(id.(uuid.UUID)); err != nil {
		c.JSON(500, gin.H{"error": "logout failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *API) Me(c *gin.Context) {
	id, _ := c.Get("userId")
	user, err := h.Auth.Repo.FindUserByID(id.(uuid.UUID))
	if err != nil {
		c.JSON(404, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func paginate(c *gin.Context) (int, int, string) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	return page, limit, c.Query("search")
}

func (h *API) List(c *gin.Context, out interface{}) {
	page, limit, search := paginate(c)
	total, err := h.University.List(out, page, limit, search)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": out, "total": total, "page": page, "limit": limit})
}

func (h *API) Dashboard(c *gin.Context) { c.JSON(200, h.University.Dashboard()) }

func (h *API) Faculties(c *gin.Context) {
	var out []models.Faculty
	h.List(c, &out)
}
func (h *API) CreateFaculty(c *gin.Context) {
	var in models.Faculty
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.University.Create(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, in)
}

func (h *API) Departments(c *gin.Context) {
	var out []models.Department
	page, limit, search := paginate(c)
	query := h.DB.Preload("Faculty").Model(&out)
	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	var total int64
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Find(&out).Error
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"data": out, "total": total, "page": page, "limit": limit})
}
func (h *API) CreateDepartment(c *gin.Context) {
	var in models.Department
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.University.Create(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, in)
}

func (h *API) Courses(c *gin.Context) {
	var out []models.Course
	h.List(c, &out)
}
func (h *API) CreateCourse(c *gin.Context) {
	var in models.Course
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.University.Create(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, in)
}

func (h *API) Students(c *gin.Context) {
	var out []models.Student
	page, limit, search := paginate(c)
	query := h.DB.Preload("User").Model(&out)
	if search != "" {
		query = query.Joins("LEFT JOIN users ON users.id = students.user_id").
			Where("students.student_number ILIKE ? OR users.email ILIKE ? OR users.first_name ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	var total int64
	query.Count(&total)
	err := query.Offset((page - 1) * limit).Limit(limit).Find(&out).Error
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"data": out, "total": total, "page": page, "limit": limit})
}

func (h *API) CreateStudent(c *gin.Context) {
	var input struct {
		Email     string    `json:"email" binding:"required,email"`
		Password  string    `json:"password" binding:"required,min=8"`
		FirstName string    `json:"firstName" binding:"required"`
		LastName  string    `json:"lastName" binding:"required"`
		ProgramID uuid.UUID `json:"programId"`
		Phone     string    `json:"phone"`
		Address   string    `json:"address"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var result models.Student
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		user, err := h.Auth.Register(dtos.RegisterRequest{
			Email: input.Email, Password: input.Password,
			FirstName: input.FirstName, LastName: input.LastName, Role: "STUDENT",
		})
		if err != nil {
			return err
		}
		var count int64
		tx.Model(&models.Student{}).Count(&count)
		result = models.Student{
			UserID: user.ID, User: *user,
			StudentNumber: "ST-" + fmt.Sprintf("%06d", count+1),
			ProgramID:     input.ProgramID, Phone: input.Phone,
			Address: input.Address, Status: "ACTIVE",
		}
		return tx.Create(&result).Error
	})
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, result)
}
