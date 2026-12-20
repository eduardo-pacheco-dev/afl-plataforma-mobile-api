package dto

import "afl-plataforma-mobile-api/internal/models"

func ProfileToData(p *models.Profile) ProfileData {
	return ProfileData{
		ID:           p.ID,
		UserID:       p.UserID,
		Phone:        p.Phone,
		Document:     p.Document,
		BirthDate:    p.BirthDate,
		AvatarURL:    p.AvatarURL,
		Bio:          p.Bio,
		Street:       p.Street,
		Number:       p.Number,
		Complement:   p.Complement,
		Neighborhood: p.Neighborhood,
		City:         p.City,
		State:        p.State,
		ZipCode:      p.ZipCode,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}
