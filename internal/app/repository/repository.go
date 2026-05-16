// internal/app/repository/repository.go
package repository

import (
	"database/sql"
	"errors"
	"time"

	"gorm.io/gorm"
)

func CreateUser(login, password, fullName, role string, terminalID *uint) error {
	var count int64
	err := GetDB().Model(&User{}).
		Where("login = ?", login).
		Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("user with this login already exists")
	}

	user := User{
		Login:        login,
		PasswordHash: password,
		FullName:     fullName,
		Role:         role,
		TerminalID:   terminalID,
	}

	return GetDB().Create(&user).Error
}

func GetUserByLogin(login string) (*User, error) {
	var user User
	err := GetDB().
		Preload("Terminal").
		Where("login = ?", login).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetCartInfoForCreator(creatorID uint) (*BorderCrossing, int, error) {
	crossing, items, err := GetDraftCrossingByCreator(creatorID)
	if err != nil {
		return nil, 0, err
	}

	return crossing, len(items), nil
}

func GetCrossingsFiltered(status, formedFrom, formedTo string) ([]BorderCrossing, error) {
	var crossings []BorderCrossing

	db := GetDB().
		Model(&BorderCrossing{}).
		Preload("Creator").
		Preload("Moderator").
		Preload("Flight").
		Preload("Terminal").
		Where("status NOT IN ?", []string{"deleted", "draft"})

	if status != "" {
		db = db.Where("status = ?", status)
	}

	if formedFrom != "" {
		db = db.Where("formed_at >= ?", formedFrom)
	}

	if formedTo != "" {
		db = db.Where("formed_at <= ?", formedTo)
	}

	err := db.Order("id DESC").Find(&crossings).Error
	return crossings, err
}

func UpdateCrossingFields(id uint, inspectionResult string) error {
	result := GetDB().
		Model(&BorderCrossing{}).
		Where("id = ? AND status <> ?", id, "deleted").
		Update("inspection_result", inspectionResult)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func GetUserByID(id uint) (*User, error) {
	var user User
	err := GetDB().
		Preload("Terminal").
		First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func CheckUserCredentials(login, password string) (*User, error) {
	user, err := GetUserByLogin(login)
	if err != nil {
		return nil, err
	}

	if user.PasswordHash != password {
		return nil, errors.New("неверный логин или пароль")
	}

	return user, nil
}

func GetFlightsForUser(userID uint) ([]Flight, error) {
	user, err := GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	var flights []Flight
	db := GetDB().Model(&Flight{}).Preload("Terminal")

	if user.Role == "operator" && user.TerminalID != nil {
		db = db.Where("terminal_id = ?", *user.TerminalID)
	}

	err = db.Order("flight_date ASC").Find(&flights).Error
	return flights, err
}

func GetFlightByID(id uint) (*Flight, error) {
	var flight Flight
	err := GetDB().
		Preload("Terminal").
		First(&flight, id).Error
	if err != nil {
		return nil, err
	}
	return &flight, nil
}

func GetPassengersByFlightID(flightID uint) ([]Passenger, error) {
	var passengers []Passenger
	err := GetDB().
		Preload("Passport").
		Where("flight_id = ?", flightID).
		Order("id ASC").
		Find(&passengers).Error
	return passengers, err
}

func GetPassengerByID(id uint) (*Passenger, error) {
	var passenger Passenger
	err := GetDB().
		Preload("Passport").
		Preload("Flight").
		Preload("Flight.Terminal").
		First(&passenger, id).Error
	if err != nil {
		return nil, err
	}
	return &passenger, nil
}

func GetPassengerPreviousCrossings(passengerID uint) ([]BorderCrossingPassenger, error) {
	var items []BorderCrossingPassenger
	err := GetDB().
		Preload("BorderCrossing").
		Preload("BorderCrossing.Terminal").
		Preload("BorderCrossing.Flight").
		Where("passenger_id = ?", passengerID).
		Order("id DESC").
		Find(&items).Error
	return items, err
}

func GetDraftCrossingByCreator(creatorID uint) (*BorderCrossing, []BorderCrossingPassenger, error) {
	var crossing BorderCrossing
	err := GetDB().
		Preload("Flight").
		Preload("Terminal").
		Where("creator_id = ? AND status = ?", creatorID, "draft").
		First(&crossing).Error
	if err != nil {
		return nil, nil, err
	}

	var items []BorderCrossingPassenger
	err = GetDB().
		Preload("Passenger").
		Preload("Passenger.Passport").
		Where("border_crossing_id = ?", crossing.ID).
		Order("queue_number ASC").
		Find(&items).Error
	if err != nil {
		return nil, nil, err
	}

	return &crossing, items, nil
}

func GetCrossingByID(id uint) (*BorderCrossing, []BorderCrossingPassenger, error) {
	var crossing BorderCrossing
	err := GetDB().
		Preload("Creator").
		Preload("Moderator").
		Preload("Flight").
		Preload("Terminal").
		First(&crossing, id).Error
	if err != nil {
		return nil, nil, err
	}

	if crossing.Status == "deleted" {
		return nil, nil, gorm.ErrRecordNotFound
	}

	var items []BorderCrossingPassenger
	err = GetDB().
		Preload("Passenger").
		Preload("Passenger.Passport").
		Where("border_crossing_id = ?", id).
		Order("queue_number ASC").
		Find(&items).Error
	if err != nil {
		return nil, nil, err
	}

	return &crossing, items, nil
}

func GetOrCreateDraftCrossingForPassenger(creatorID uint, passengerID uint) (*BorderCrossing, error) {
	passenger, err := GetPassengerByID(passengerID)
	if err != nil {
		return nil, err
	}

	user, err := GetUserByID(creatorID)
	if err != nil {
		return nil, err
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != passenger.Flight.TerminalID {
		return nil, errors.New("оператор не может работать с другим терминалом")
	}

	var crossing BorderCrossing
	err = GetDB().
		Where("creator_id = ? AND status = ?", creatorID, "draft").
		First(&crossing).Error

	if err == nil {
		if crossing.FlightID != passenger.FlightID {
			return nil, errors.New("нельзя добавить пассажира из другого рейса")
		}
		return &crossing, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	crossing = BorderCrossing{
		Status:           "draft",
		CreatorID:        creatorID,
		TerminalID:       passenger.Flight.TerminalID,
		FlightID:         passenger.FlightID,
		InspectionResult: "Черновик проверки",
		ApprovedCount:    0,
	}

	if err := GetDB().Create(&crossing).Error; err != nil {
		return nil, err
	}

	return &crossing, nil
}

func AddPassengerToDraftCrossing(creatorID uint, passengerID uint) error {
	db := GetDB()

	crossing, err := GetOrCreateDraftCrossingForPassenger(creatorID, passengerID)
	if err != nil {
		return err
	}

	var count int64
	err = db.Model(&BorderCrossingPassenger{}).
		Where("border_crossing_id = ? AND passenger_id = ?", crossing.ID, passengerID).
		Count(&count).Error
	if err != nil {
		return err
	}

	if count == 0 {
		var nextQueue int64
		err = db.Model(&BorderCrossingPassenger{}).
			Where("border_crossing_id = ?", crossing.ID).
			Count(&nextQueue).Error
		if err != nil {
			return err
		}

		item := BorderCrossingPassenger{
			BorderCrossingID: crossing.ID,
			PassengerID:      passengerID,
			QueueNumber:      int(nextQueue) + 1,
			Decision:         "pending",
			IsMain:           nextQueue == 0,
		}

		if err := db.Create(&item).Error; err != nil {
			return err
		}
	}

	return recalcApprovedCount(crossing.ID)
}

func SetPassengerDecision(crossingID uint, passengerID uint, decision string) error {
	db := GetDB()

	result := db.Model(&BorderCrossingPassenger{}).
		Where("border_crossing_id = ? AND passenger_id = ?", crossingID, passengerID).
		Update("decision", decision)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return recalcApprovedCount(crossingID)
}

func recalcApprovedCount(crossingID uint) error {
	db := GetDB()

	return db.Model(&BorderCrossing{}).
		Where("id = ?", crossingID).
		Update("approved_count", db.Model(&BorderCrossingPassenger{}).
			Select("COUNT(*)").
			Where("border_crossing_id = ? AND decision = ?", crossingID, "allowed")).
		Error
}

func DeleteCrossingByID(id uint) error {
	sqlDB, err := GetDB().DB()
	if err != nil {
		return err
	}

	result, err := sqlDB.Exec(`
		UPDATE border_crossings
		SET status = 'deleted'
		WHERE id = $1
	`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func CompleteCrossingByID(id uint, moderatorID *uint) error {
	sqlDB, err := GetDB().DB()
	if err != nil {
		return err
	}

	var result sql.Result
	now := time.Now()

	if moderatorID != nil {
		result, err = sqlDB.Exec(`
			UPDATE border_crossings
			SET status = 'completed',
			    completed_at = $2,
			    moderator_id = $3,
			    inspection_result = 'Проверка завершена выполнением'
			WHERE id = $1
		`, id, now, *moderatorID)
	} else {
		result, err = sqlDB.Exec(`
			UPDATE border_crossings
			SET status = 'completed',
			    completed_at = $2,
			    inspection_result = 'Проверка завершена выполнением'
			WHERE id = $1
		`, id, now)
	}
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func RejectCrossingByID(id uint, moderatorID *uint) error {
	sqlDB, err := GetDB().DB()
	if err != nil {
		return err
	}

	var result sql.Result
	now := time.Now()

	if moderatorID != nil {
		result, err = sqlDB.Exec(`
			UPDATE border_crossings
			SET status = 'rejected',
			    completed_at = $2,
			    moderator_id = $3,
			    inspection_result = 'Проверка завершена с отказом'
			WHERE id = $1
		`, id, now, *moderatorID)
	} else {
		result, err = sqlDB.Exec(`
			UPDATE border_crossings
			SET status = 'rejected',
			    completed_at = $2,
			    inspection_result = 'Проверка завершена с отказом'
			WHERE id = $1
		`, id, now)
	}
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows)
}

func UpdateCrossingPassengerFields(borderCrossingID uint, passengerID uint, queueNumber int, decision string, isMain bool) error {
	result := GetDB().
		Model(&BorderCrossingPassenger{}).
		Where("border_crossing_id = ? AND passenger_id = ?", borderCrossingID, passengerID).
		Updates(map[string]interface{}{
			"queue_number": queueNumber,
			"decision":     decision,
			"is_main":      isMain,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return recalcApprovedCount(borderCrossingID)
}

func DeletePassengerFromCrossing(borderCrossingID uint, passengerID uint) error {
	result := GetDB().
		Where("border_crossing_id = ? AND passenger_id = ?", borderCrossingID, passengerID).
		Delete(&BorderCrossingPassenger{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return recalcApprovedCount(borderCrossingID)
}

func GetFlightWithPassengersByID(id uint) (*Flight, []Passenger, error) {
	var flight Flight
	err := GetDB().
		Preload("Terminal").
		First(&flight, id).Error
	if err != nil {
		return nil, nil, err
	}

	var passengers []Passenger
	err = GetDB().
		Preload("Passport").
		Where("flight_id = ?", id).
		Order("id ASC").
		Find(&passengers).Error
	if err != nil {
		return nil, nil, err
	}

	return &flight, passengers, nil
}
