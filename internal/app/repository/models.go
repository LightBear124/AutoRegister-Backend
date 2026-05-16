// internal/app/repository/models.go
package repository

import "time"

type Terminal struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"size:100;not null"`
	Code string `gorm:"size:20;not null;unique"`
}

func (Terminal) TableName() string {
	return "terminals"
}

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Login        string `gorm:"size:100;not null;unique"`
	PasswordHash string `gorm:"size:255;not null"`
	FullName     string `gorm:"size:255;not null"`
	Role         string `gorm:"size:50;not null"`
	TerminalID   *uint
	CreatedAt    time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`

	Terminal *Terminal `gorm:"foreignKey:TerminalID;references:ID"`
}

func (User) TableName() string {
	return "users"
}

type Flight struct {
	ID           uint      `gorm:"primaryKey"`
	TerminalID   uint      `gorm:"not null"`
	FlightNumber string    `gorm:"size:50;not null"`
	Direction    string    `gorm:"size:20;not null"`
	RouteName    string    `gorm:"size:255;not null"`
	FlightDate   time.Time `gorm:"not null"`
	Status       string    `gorm:"size:30;not null"`

	Terminal Terminal `gorm:"foreignKey:TerminalID;references:ID"`
}

func (Flight) TableName() string {
	return "flights"
}

type Passport struct {
	ID             uint      `gorm:"primaryKey"`
	PassportNumber string    `gorm:"size:50;not null;unique"`
	FullName       string    `gorm:"size:255;not null"`
	Citizenship    string    `gorm:"size:100;not null"`
	ExpiryDate     time.Time `gorm:"type:date;not null"`
	Description    string    `gorm:"type:text;not null"`
	ImageURL       *string   `gorm:"size:500"`
	VideoURL       *string   `gorm:"size:500"`
	Status         string    `gorm:"size:20;not null;default:active"`
}

func (Passport) TableName() string {
	return "passports"
}

type Passenger struct {
	ID                 uint      `gorm:"primaryKey"`
	FlightID           uint      `gorm:"not null"`
	PassportID         uint      `gorm:"not null"`
	FullName           string    `gorm:"size:255;not null"`
	SeatNumber         string    `gorm:"size:20;not null"`
	BirthDate          time.Time `gorm:"type:date;not null"`
	PreviousTripsCount int       `gorm:"not null;default:0"`

	Flight   Flight   `gorm:"foreignKey:FlightID;references:ID"`
	Passport Passport `gorm:"foreignKey:PassportID;references:ID"`
}

func (Passenger) TableName() string {
	return "passengers"
}

type BorderCrossing struct {
	ID               uint      `gorm:"primaryKey"`
	Status           string    `gorm:"size:20;not null"`
	CreatedAt        time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	CreatorID        uint      `gorm:"not null"`
	FormedAt         *time.Time
	CompletedAt      *time.Time
	ModeratorID      *uint
	TerminalID       uint   `gorm:"not null"`
	FlightID         uint   `gorm:"not null"`
	InspectionResult string `gorm:"size:255"`
	ApprovedCount    int    `gorm:"not null;default:0"`

	Creator   User     `gorm:"foreignKey:CreatorID;references:ID"`
	Moderator *User    `gorm:"foreignKey:ModeratorID;references:ID"`
	Terminal  Terminal `gorm:"foreignKey:TerminalID;references:ID"`
	Flight    Flight   `gorm:"foreignKey:FlightID;references:ID"`
}

func (BorderCrossing) TableName() string {
	return "border_crossings"
}

type BorderCrossingPassenger struct {
	ID               uint   `gorm:"primaryKey"`
	BorderCrossingID uint   `gorm:"not null;uniqueIndex:uq_border_crossing_passenger"`
	PassengerID      uint   `gorm:"not null;uniqueIndex:uq_border_crossing_passenger"`
	QueueNumber      int    `gorm:"not null;default:1"`
	Decision         string `gorm:"size:20;not null;default:pending"`
	IsMain           bool   `gorm:"not null;default:false"`

	BorderCrossing BorderCrossing `gorm:"foreignKey:BorderCrossingID;references:ID"`
	Passenger      Passenger      `gorm:"foreignKey:PassengerID;references:ID"`
}

func (BorderCrossingPassenger) TableName() string {
	return "border_crossing_passengers"
}
