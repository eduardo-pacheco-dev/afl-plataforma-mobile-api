package repository

import (
	"errors"

	"afl-plataforma-mobile-api/internal/models"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("usuário não encontrado")

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	if err := r.db.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) List(page, limit int, status, role string) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	countQuery := r.db.Model(&models.User{})
	if status != "" {
		countQuery = countQuery.Where("status = ?", status)
	}
	if role != "" {
		countQuery = countQuery.Where("role = ?", role)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	listQuery := r.db.Order("id ASC").Limit(limit).Offset(offset)
	if status != "" {
		listQuery = listQuery.Where("status = ?", status)
	}
	if role != "" {
		listQuery = listQuery.Where("role = ?", role)
	}
	if err := listQuery.Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
