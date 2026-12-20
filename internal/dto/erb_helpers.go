package dto

import "afl-plataforma-mobile-api/internal/models"

func ERBToData(e *models.ERB) ERBData {
	technologies := e.Technologies
	if technologies == nil {
		technologies = []string{}
	}
	return ERBData{
		ID:           e.ID,
		Code:         e.Code,
		SiteID:       e.SiteID,
		EndID:        e.EndID,
		OperatorName: e.OperatorName,
		Technologies: technologies,
		Status:       e.Status,
		Municipality: e.Municipality,
		UF:           e.UF,
		Latitude:     e.Latitude,
		Longitude:    e.Longitude,
		Address:      e.Address,
		Notes:        e.Notes,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

func ERBsToData(erbs []models.ERB) []ERBData {
	result := make([]ERBData, 0, len(erbs))
	for i := range erbs {
		result = append(result, ERBToData(&erbs[i]))
	}
	return result
}
