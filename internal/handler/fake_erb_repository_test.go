package handler

import (
	"sort"
	"time"

	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"
)

type fakeERBRepo struct {
	erbs        map[uint]*models.ERB
	nextID      uint
	createErr   error
	findErr     error
	existsErr   error
	existsQueue []bool
	updateErr   error
	deleteErr   error
	listErr     error
}

func newFakeERBRepo() *fakeERBRepo {
	return &fakeERBRepo{erbs: make(map[uint]*models.ERB), nextID: 1}
}

func (f *fakeERBRepo) add(erb models.ERB) *models.ERB {
	if erb.ID == 0 {
		erb.ID = f.nextID
		f.nextID++
	}
	if erb.Status == "" {
		erb.Status = "active"
	}
	if erb.CreatedAt.IsZero() {
		erb.CreatedAt = time.Now()
	}
	if erb.UpdatedAt.IsZero() {
		erb.UpdatedAt = erb.CreatedAt
	}
	copied := erb
	f.erbs[erb.ID] = &copied
	return &copied
}

func (f *fakeERBRepo) Create(erb *models.ERB) error {
	if f.createErr != nil {
		return f.createErr
	}
	now := time.Now()
	erb.ID = f.nextID
	f.nextID++
	erb.CreatedAt = now
	erb.UpdatedAt = now
	copied := *erb
	f.erbs[erb.ID] = &copied
	return nil
}

func (f *fakeERBRepo) FindByID(id uint) (*models.ERB, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	erb, ok := f.erbs[id]
	if !ok {
		return nil, repository.ErrERBNotFound
	}
	copied := *erb
	return &copied, nil
}

func (f *fakeERBRepo) ExistsByCode(code string) (bool, error) {
	if f.existsErr != nil {
		return false, f.existsErr
	}
	if len(f.existsQueue) > 0 {
		result := f.existsQueue[0]
		f.existsQueue = f.existsQueue[1:]
		return result, nil
	}
	for _, erb := range f.erbs {
		if erb.Code == code {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeERBRepo) Update(erb *models.ERB) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	existing, ok := f.erbs[erb.ID]
	if !ok {
		return repository.ErrERBNotFound
	}
	erb.CreatedAt = existing.CreatedAt
	erb.UpdatedAt = time.Now()
	copied := *erb
	f.erbs[erb.ID] = &copied
	return nil
}

func (f *fakeERBRepo) Delete(id uint) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if _, ok := f.erbs[id]; !ok {
		return repository.ErrERBNotFound
	}
	delete(f.erbs, id)
	return nil
}

func (f *fakeERBRepo) List(page, limit int) ([]models.ERB, int64, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	all := make([]models.ERB, 0, len(f.erbs))
	for _, erb := range f.erbs {
		all = append(all, *erb)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })

	total := int64(len(all))
	start := (page - 1) * limit
	if start >= len(all) {
		return []models.ERB{}, total, nil
	}
	end := start + limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}
