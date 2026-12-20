package dto

import "afl-plataforma-mobile-api/internal/models"

func ERBToData(e *models.ERB) ERBData {
	return ERBData{
		ID:         e.ID,
		Code:       e.Code,
		SiteID:     e.SiteID,
		EndID:      e.EndID,
		Name:       e.Name,
		Operator:   e.Operator,
		Technology: e.Technology,
		Latitude:   e.Latitude,
		Longitude:  e.Longitude,
		Address:    e.Address,
		City:       e.City,
		State:      e.State,
		Status:     e.Status,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
	}
}

func ERBsToData(erbs []models.ERB) []ERBData {
	result := make([]ERBData, 0, len(erbs))
	for i := range erbs {
		result = append(result, ERBToData(&erbs[i]))
	}
	return result
}
