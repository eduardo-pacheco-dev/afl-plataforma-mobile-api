package dto

import "afl-plataforma-mobile-api/internal/models"

func UserToData(u *models.User) UserData {
	return UserData{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Status:    u.Status,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func UsersToData(users []models.User) []UserData {
	result := make([]UserData, 0, len(users))
	for i := range users {
		result = append(result, UserToData(&users[i]))
	}
	return result
}
