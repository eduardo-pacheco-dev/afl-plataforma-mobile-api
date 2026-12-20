package handler

import (
	"sort"
	"strings"
	"time"

	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"
)

type fakeERBRepo struct {
	erbs      map[uint]*models.ERB
	nextID    uint
	createErr error
	findErr   error
	updateErr error
	deleteErr error
	listErr   error
	codesErr  error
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
		erb.Status = models.ERBStatusActive
	}
	if erb.Technologies == nil {
		erb.Technologies = []string{"4G"}
	}
	if erb.CreatedAt.IsZero() {
		erb.CreatedAt = time.Now()
	}
	if erb.UpdatedAt.IsZero() {
		erb.UpdatedAt = erb.CreatedAt
	}
	copied := erb
	copied.Technologies = append([]string(nil), erb.Technologies...)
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
	copied.Technologies = append([]string(nil), erb.Technologies...)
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
	copied.Technologies = append([]string(nil), erb.Technologies...)
	return &copied, nil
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
	copied.Technologies = append([]string(nil), erb.Technologies...)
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

func (f *fakeERBRepo) ListCodesByUF(uf string) ([]string, error) {
	if f.codesErr != nil {
		return nil, f.codesErr
	}
	prefix := "ERB-" + strings.ToUpper(uf) + "-"
	var codes []string
	for _, erb := range f.erbs {
		if strings.HasPrefix(erb.Code, prefix) {
			codes = append(codes, erb.Code)
		}
	}
	sort.Strings(codes)
	return codes, nil
}

func (f *fakeERBRepo) List(filter repository.ERBListFilter) ([]models.ERB, int64, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	query := strings.ToLower(filter.Query)
	all := make([]models.ERB, 0, len(f.erbs))
	for _, erb := range f.erbs {
		if filter.Status != "" && erb.Status != filter.Status {
			continue
		}
		if filter.UF != "" && erb.UF != filter.UF {
			continue
		}
		if filter.Technology != "" {
			found := false
			for _, t := range erb.Technologies {
				if t == filter.Technology {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				erb.Code, erb.SiteID, erb.EndID, erb.OperatorName, erb.Municipality, erb.UF,
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		all = append(all, *erb)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Code < all[j].Code })

	total := int64(len(all))
	start := (filter.Page - 1) * filter.Limit
	if start >= len(all) {
		return []models.ERB{}, total, nil
	}
	end := start + filter.Limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}
