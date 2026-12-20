package repository

import (
	"errors"
	"fmt"

	"afl-plataforma-mobile-api/internal/models"

	"gorm.io/gorm"
)

var ErrERBNotFound = errors.New("ERB não encontrada")

type ERBListFilter struct {
	Page       int
	Limit      int
	Query      string
	Status     string
	UF         string
	Technology string
}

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

func (r *ERBRepository) ListCodesByUF(uf string) ([]string, error) {
	var codes []string
	prefix := fmt.Sprintf("ERB-%s-%%", uf)
	if err := r.db.Model(&models.ERB{}).Where("code LIKE ?", prefix).Pluck("code", &codes).Error; err != nil {
		return nil, err
	}
	return codes, nil
}

func (r *ERBRepository) List(filter ERBListFilter) ([]models.ERB, int64, error) {
	applyFilters := func(tx *gorm.DB) *gorm.DB {
		if filter.Query != "" {
			like := "%" + filter.Query + "%"
			tx = tx.Where(
				"code LIKE ? OR site_id LIKE ? OR end_id LIKE ? OR operator_name LIKE ? OR municipality LIKE ? OR uf LIKE ?",
				like, like, like, like, like, like,
			)
		}
		if filter.Status != "" {
			tx = tx.Where("status = ?", filter.Status)
		}
		if filter.UF != "" {
			tx = tx.Where("uf = ?", filter.UF)
		}
		if filter.Technology != "" {
			tx = tx.Where("JSON_CONTAINS(technologies, ?)", fmt.Sprintf("%q", filter.Technology))
		}
		return tx
	}

	var total int64
	if err := applyFilters(r.db.Model(&models.ERB{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var erbs []models.ERB
	offset := (filter.Page - 1) * filter.Limit
	if err := applyFilters(r.db.Model(&models.ERB{})).Order("code ASC").Limit(filter.Limit).Offset(offset).Find(&erbs).Error; err != nil {
		return nil, 0, err
	}

	return erbs, total, nil
}
