package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"university-system/models"
)

type Repository struct{ DB *gorm.DB }

func (r *Repository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *Repository) FindUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.DB.First(&user, "id = ?", id).Error
	return &user, err
}

func (r *Repository) CreateUser(user *models.User) error { return r.DB.Create(user).Error }
func (r *Repository) SaveUser(user *models.User) error   { return r.DB.Save(user).Error }

func (r *Repository) Paginate(value interface{}, page, limit int, search string) (int64, error) {
	query := r.DB.Model(value)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, query.Offset((page - 1) * limit).Limit(limit).Find(value).Error
}
