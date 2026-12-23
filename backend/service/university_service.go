package service

import (
	"gorm.io/gorm"
	"university-system/models"
)

type UniversityService struct{ DB *gorm.DB }

func (s *UniversityService) List(out interface{}, page, limit int, search string) (int64, error) {
	query := s.DB.Model(out)
	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	err := query.Offset((page - 1) * limit).Limit(limit).Find(out).Error
	return count, err
}

func (s *UniversityService) Create(in interface{}) error { return s.DB.Create(in).Error }
func (s *UniversityService) Get(out interface{}, id string) error {
	return s.DB.First(out, "id = ?", id).Error
}
func (s *UniversityService) Update(in interface{}) error { return s.DB.Save(in).Error }
func (s *UniversityService) Delete(in interface{}, id string) error {
	return s.DB.Delete(in, "id = ?", id).Error
}

func (s *UniversityService) Dashboard() map[string]interface{} {
	count := func(out interface{}) int64 { var n int64; s.DB.Model(out).Count(&n); return n }
	var revenue float64
	s.DB.Raw("SELECT COALESCE(SUM(CASE WHEN status = 'PAID' THEN amount ELSE 0 END), 0) FROM payments").Scan(&revenue)
	return map[string]interface{}{
		"students":    count(&models.Student{}),
		"courses":     count(&models.Course{}),
		"departments": count(&models.Department{}),
		"lecturers":   count(&[]models.User{}),
		"revenue":     revenue,
	}
}
