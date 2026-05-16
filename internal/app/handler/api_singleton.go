package handler

import "webapp/internal/app/repository"

// Фиксированный пользователь для ЛР3, как требует задание.
// Можно менять ID для демонстрации разных сценариев.
const apiCurrentUserID uint = 1

var apiCurrentUserInstance *repository.User

func GetAPICurrentUser() (*repository.User, error) {
	if apiCurrentUserInstance != nil {
		return apiCurrentUserInstance, nil
	}

	user, err := repository.GetUserByID(apiCurrentUserID)
	if err != nil {
		return nil, err
	}

	apiCurrentUserInstance = user
	return apiCurrentUserInstance, nil
}
