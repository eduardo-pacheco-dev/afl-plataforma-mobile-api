package repository

import (
	"errors"

	"afl-plataforma-mobile-api/internal/models"

	"gorm.io/gorm"
)

var ErrERBNotFound = errors.New("ERB não encontrada")

type ERBRepository struct {
	db *gorm.DB
}

func NewERBRepository(db *gorm.DB) *ERBRepository {
	return &ERBRepository{db: db}
}

func (r *ERBRepository) Create(erb *models.ERB) error {
	return r.db.Create(erb).Error
}

func (r *ERBRepository) FindByID(id uint) (*models.ERB, error) {
	var erb models.ERB
	err := r.db.First(&erb, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrERBNotFound
		}
		return nil, err
	}
	return &erb, nil
}

func (r *ERBRepository) ExistsByCode(code string) (bool, error) {
	var count int64
	if err := r.db.Model(&models.ERB{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ERBRepository) Update(erb *models.ERB) error {
	return r.db.Save(erb).Error
}

func (r *ERBRepository) Delete(id uint) error {
	result := r.db.Delete(&models.ERB{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrERBNotFound
	}
	return nil
}

func (r *ERBRepository) List(page, limit int) ([]models.ERB, int64, error) {
	var erbs []models.ERB
	var total int64

	if err := r.db.Model(&models.ERB{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := r.db.Order("id ASC").Limit(limit).Offset(offset).Find(&erbs).Error; err != nil {
		return nil, 0, err
	}

	return erbs, total, nil
}
