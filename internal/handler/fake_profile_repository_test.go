package handler

import (
	"time"

	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/repository"
)

type fakeProfileRepo struct {
	profiles  map[uint]*models.Profile
	nextID    uint
	createErr error
	findErr   error
	existsErr error
	updateErr error
	deleteErr error
}

func newFakeProfileRepo() *fakeProfileRepo {
	return &fakeProfileRepo{profiles: make(map[uint]*models.Profile), nextID: 1}
}

func (f *fakeProfileRepo) add(profile models.Profile) *models.Profile {
	if profile.ID == 0 {
		profile.ID = f.nextID
		f.nextID++
	}
	if profile.CreatedAt.IsZero() {
		profile.CreatedAt = time.Now()
	}
	if profile.UpdatedAt.IsZero() {
		profile.UpdatedAt = profile.CreatedAt
	}
	copied := profile
	f.profiles[profile.UserID] = &copied
	return &copied
}

func (f *fakeProfileRepo) Create(profile *models.Profile) error {
	if f.createErr != nil {
		return f.createErr
	}
	now := time.Now()
	profile.ID = f.nextID
	f.nextID++
	profile.CreatedAt = now
	profile.UpdatedAt = now
	copied := *profile
	f.profiles[profile.UserID] = &copied
	return nil
}

func (f *fakeProfileRepo) FindByUserID(userID uint) (*models.Profile, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	profile, ok := f.profiles[userID]
	if !ok {
		return nil, repository.ErrProfileNotFound
	}
	copied := *profile
	return &copied, nil
}

func (f *fakeProfileRepo) ExistsByUserID(userID uint) (bool, error) {
	if f.existsErr != nil {
		return false, f.existsErr
	}
	_, ok := f.profiles[userID]
	return ok, nil
}

func (f *fakeProfileRepo) Update(profile *models.Profile) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	existing, ok := f.profiles[profile.UserID]
	if !ok {
		return repository.ErrProfileNotFound
	}
	profile.CreatedAt = existing.CreatedAt
	profile.UpdatedAt = time.Now()
	copied := *profile
	f.profiles[profile.UserID] = &copied
	return nil
}

func (f *fakeProfileRepo) DeleteByUserID(userID uint) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if _, ok := f.profiles[userID]; !ok {
		return repository.ErrProfileNotFound
	}
	delete(f.profiles, userID)
	return nil
}
