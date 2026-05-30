package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"webapp/internal/app/repository"
)

type APIErrorResponse struct {
	Error string `json:"error"`
}

type APIResponse struct {
	Success    bool        `json:"success"`
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
}

type APISuccessResponse struct {
	Message string `json:"message"`
}

type RegisterRequest struct {
	Login      string `json:"login"`
	Password   string `json:"password"`
	FullName   string `json:"full_name"`
	Role       string `json:"role"`
	TerminalID *uint  `json:"terminal_id"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type CartResponse struct {
	ID    uint `json:"id"`
	Count int  `json:"count"`
}

type CrossingPassengerAPIResponse struct {
	PassengerID      uint   `json:"passenger_id"`
	FullName         string `json:"full_name"`
	PassportNumber   string `json:"passport_number"`
	Citizenship      string `json:"citizenship"`
	SeatNumber       string `json:"seat_number"`
	QueueNumber      int    `json:"queue_number"`
	Decision         string `json:"decision"`
	IsMain           bool   `json:"is_main"`
	PassportImageURL string `json:"passport_image_url,omitempty"`
}

type CrossingDetailResponse struct {
	ID               uint                           `json:"id"`
	Status           string                         `json:"status"`
	CreatorLogin     string                         `json:"creator_login"`
	ModeratorLogin   *string                        `json:"moderator_login"`
	FlightNumber     string                         `json:"flight_number"`
	TerminalName     string                         `json:"terminal_name"`
	InspectionResult string                         `json:"inspection_result"`
	ApprovedCount    int                            `json:"approved_count"`
	Passengers       []CrossingPassengerAPIResponse `json:"passengers"`
}

type CrossingListItemResponse struct {
	ID               uint    `json:"id"`
	Status           string  `json:"status"`
	CreatorLogin     string  `json:"creator_login"`
	ModeratorLogin   *string `json:"moderator_login"`
	FlightNumber     string  `json:"flight_number"`
	TerminalName     string  `json:"terminal_name"`
	InspectionResult string  `json:"inspection_result"`
	ApprovedCount    int     `json:"approved_count"`
}

type UpdateCrossingRequest struct {
	InspectionResult string `json:"inspection_result"`
}

type CrossingPassengerCreateRequest struct {
	PassengerID uint `json:"passenger_id"`
}

type CrossingPassengerUpdateRequest struct {
	BorderCrossingID uint   `json:"border_crossing_id"`
	PassengerID      uint   `json:"passenger_id"`
	QueueNumber      int    `json:"queue_number"`
	Decision         string `json:"decision"`
	IsMain           bool   `json:"is_main"`
}

type CrossingPassengerDeleteRequest struct {
	BorderCrossingID uint `json:"border_crossing_id"`
	PassengerID      uint `json:"passenger_id"`
}

type FlightListItemResponse struct {
	ID           uint   `json:"id"`
	FlightNumber string `json:"flight_number"`
	Status       string `json:"status"`
	TerminalName string `json:"terminal_name"`
	Direction    string `json:"direction"`
	RouteName    string `json:"route_name"`
	FlightDate   string `json:"flight_date"`
}

type FlightPassengerResponse struct {
	ID             uint   `json:"id"`
	FullName       string `json:"full_name"`
	SeatNumber     string `json:"seat_number"`
	Citizenship    string `json:"citizenship"`
	PassportNumber string `json:"passport_number"`
	BirthDate      string `json:"birth_date"`
	ExpiryDate     string `json:"expiry_date"`
	Description    string `json:"description"`
	PreviousTrips  int    `json:"previous_trips_count"`
	ImageURL       string `json:"image_url"`
}

type FlightDetailResponse struct {
	ID           uint                      `json:"id"`
	FlightNumber string                    `json:"flight_number"`
	Status       string                    `json:"status"`
	TerminalName string                    `json:"terminal_name"`
	Direction    string                    `json:"direction"`
	RouteName    string                    `json:"route_name"`
	FlightDate   string                    `json:"flight_date"`
	Passengers   []FlightPassengerResponse `json:"passengers"`
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := APIResponse{
		Success:    status >= 200 && status < 300,
		StatusCode: status,
	}

	if status >= 200 && status < 300 {
		response.Data = payload

		if successPayload, ok := payload.(APISuccessResponse); ok {
			response.Message = successPayload.Message
		}
	} else {
		response.Error = "request failed"

		if errorPayload, ok := payload.(APIErrorResponse); ok {
			response.Error = errorPayload.Error
		}
	}

	_ = json.NewEncoder(w).Encode(response)
}

// USERS

func APIRegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	if req.Login == "" || req.Password == "" || req.FullName == "" {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{
			Error: "login, password and full_name are required",
		})
		return
	}

	if req.Role == "" {
		req.Role = "operator"
	}

	if err := repository.CreateUser(req.Login, req.Password, req.FullName, req.Role, req.TerminalID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, APISuccessResponse{Message: "user registered"})
}

func APILoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	user, err := repository.CheckUserCredentials(req.Login, req.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, APIErrorResponse{Error: "invalid credentials"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "authenticated",
		"user": map[string]interface{}{
			"id":          user.ID,
			"login":       user.Login,
			"full_name":   user.FullName,
			"role":        user.Role,
			"terminal_id": user.TerminalID,
		},
	})
}

func APILogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{Message: "deauthorized"})
}

// CART

func APICartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	user, err := GetAPICurrentUser()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	crossing, count, err := repository.GetCartInfoForCreator(user.ID)
	if err != nil {
		writeJSON(w, http.StatusOK, CartResponse{ID: 0, Count: 0})
		return
	}

	writeJSON(w, http.StatusOK, CartResponse{
		ID:    crossing.ID,
		Count: count,
	})
}

// CROSSINGS LIST

func APICrossingsListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	status := r.URL.Query().Get("status")
	formedFrom := r.URL.Query().Get("formed_from")
	formedTo := r.URL.Query().Get("formed_to")

	crossings, err := repository.GetCrossingsFiltered(status, formedFrom, formedTo)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	response := make([]CrossingListItemResponse, 0, len(crossings))
	for _, item := range crossings {
		var moderatorLogin *string
		if item.ModeratorID != nil {
			login := item.Moderator.Login
			moderatorLogin = &login
		}

		response = append(response, CrossingListItemResponse{
			ID:               item.ID,
			Status:           item.Status,
			CreatorLogin:     item.Creator.Login,
			ModeratorLogin:   moderatorLogin,
			FlightNumber:     item.Flight.FlightNumber,
			TerminalName:     item.Terminal.Name,
			InspectionResult: item.InspectionResult,
			ApprovedCount:    item.ApprovedCount,
		})
	}

	writeJSON(w, http.StatusOK, response)
}

// CROSSINGS BY ID / DELETE / COMPLETE / REJECT

func APICrossingByIDHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	// /api/crossings/{id}
	// /api/crossings/{id}/complete
	// /api/crossings/{id}/reject
	if len(parts) < 3 || parts[0] != "api" || parts[1] != "crossings" {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid path"})
		return
	}

	id64, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid crossing id"})
		return
	}

	crossingID := uint(id64)

	if len(parts) == 3 {
		switch r.Method {
		case http.MethodGet:
			APICrossingDetailHandler(w, r, crossingID)
			return
		case http.MethodPut:
			APICrossingUpdateHandler(w, r, crossingID)
			return
		case http.MethodDelete:
			APICrossingDeleteHandler(w, r, crossingID)
			return
		default:
			writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
			return
		}
	}

	if len(parts) == 4 && r.Method == http.MethodPut {
		switch parts[3] {
		case "complete":
			APICrossingCompleteHandler(w, r, crossingID)
			return
		case "reject":
			APICrossingRejectHandler(w, r, crossingID)
			return
		default:
			writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "unknown action"})
			return
		}
	}

	writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
}

func APICrossingDetailHandler(w http.ResponseWriter, r *http.Request, crossingID uint) {
	crossing, items, err := repository.GetCrossingByID(crossingID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, APIErrorResponse{Error: "crossing not found"})
		return
	}

	var creatorLogin string
	if crossing.Creator.Login != "" {
		creatorLogin = crossing.Creator.Login
	}

	var moderatorLogin *string
	if crossing.ModeratorID != nil {
		login := crossing.Moderator.Login
		moderatorLogin = &login
	}

	passengers := make([]CrossingPassengerAPIResponse, 0, len(items))
	for _, item := range items {
		imageURL := ""
		if item.Passenger.Passport.ImageURL != nil {
			imageURL = *item.Passenger.Passport.ImageURL
		}

		passengers = append(passengers, CrossingPassengerAPIResponse{
			PassengerID:      item.PassengerID,
			FullName:         item.Passenger.FullName,
			PassportNumber:   item.Passenger.Passport.PassportNumber,
			Citizenship:      item.Passenger.Passport.Citizenship,
			SeatNumber:       item.Passenger.SeatNumber,
			QueueNumber:      item.QueueNumber,
			Decision:         item.Decision,
			IsMain:           item.IsMain,
			PassportImageURL: imageURL,
		})
	}

	response := CrossingDetailResponse{
		ID:               crossing.ID,
		Status:           crossing.Status,
		CreatorLogin:     creatorLogin,
		ModeratorLogin:   moderatorLogin,
		FlightNumber:     crossing.Flight.FlightNumber,
		TerminalName:     crossing.Terminal.Name,
		InspectionResult: crossing.InspectionResult,
		ApprovedCount:    crossing.ApprovedCount,
		Passengers:       passengers,
	}

	writeJSON(w, http.StatusOK, response)
}

func APICrossingUpdateHandler(w http.ResponseWriter, r *http.Request, crossingID uint) {
	var req UpdateCrossingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	if req.InspectionResult == "" {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{
			Error: "inspection_result is required",
		})
		return
	}

	if err := repository.UpdateCrossingFields(crossingID, req.InspectionResult); err != nil {
		writeJSON(w, http.StatusNotFound, APIErrorResponse{Error: "crossing not found"})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{Message: "crossing updated"})
}

func APICrossingDeleteHandler(w http.ResponseWriter, r *http.Request, crossingID uint) {
	if err := repository.DeleteCrossingByID(crossingID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{Message: "crossing deleted"})
}

func APICrossingCompleteHandler(w http.ResponseWriter, r *http.Request, crossingID uint) {
	user, err := GetAPICurrentUser()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	var moderatorID *uint
	if user.Role == "moderator" {
		moderatorID = &user.ID
	}

	if err := repository.CompleteCrossingByID(crossingID, moderatorID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{Message: "crossing completed"})
}

func APICrossingRejectHandler(w http.ResponseWriter, r *http.Request, crossingID uint) {
	user, err := GetAPICurrentUser()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	var moderatorID *uint
	if user.Role == "moderator" {
		moderatorID = &user.ID
	}

	if err := repository.RejectCrossingByID(crossingID, moderatorID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{Message: "crossing rejected"})
}

// CROSSING PASSENGERS

func APICrossingPassengerRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		APICrossingPassengerCreateHandler(w, r)
	case http.MethodPut:
		APICrossingPassengerUpdateHandler(w, r)
	case http.MethodDelete:
		APICrossingPassengerDeleteHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
	}
}

func APICrossingPassengerCreateHandler(w http.ResponseWriter, r *http.Request) {
	user, err := GetAPICurrentUser()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	var req CrossingPassengerCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	if req.PassengerID == 0 {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "passenger_id is required"})
		return
	}

	if err := repository.AddPassengerToDraftCrossing(user.ID, req.PassengerID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: err.Error()})
		return
	}

	crossing, count, err := repository.GetCartInfoForCreator(user.ID)
	if err != nil {
		writeJSON(w, http.StatusCreated, APISuccessResponse{Message: "passenger added to draft crossing"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message":            "passenger added to draft crossing",
		"border_crossing_id": crossing.ID,
		"count":              count,
	})
}

func APICrossingPassengerUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var req CrossingPassengerUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	if req.BorderCrossingID == 0 || req.PassengerID == 0 {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{
			Error: "border_crossing_id and passenger_id are required",
		})
		return
	}

	if req.QueueNumber <= 0 {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{
			Error: "queue_number must be greater than zero",
		})
		return
	}

	if req.Decision == "" {
		req.Decision = "pending"
	}

	if err := repository.UpdateCrossingPassengerFields(
		req.BorderCrossingID,
		req.PassengerID,
		req.QueueNumber,
		req.Decision,
		req.IsMain,
	); err != nil {
		writeJSON(w, http.StatusNotFound, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{
		Message: "crossing passenger updated",
	})
}

func APICrossingPassengerDeleteHandler(w http.ResponseWriter, r *http.Request) {
	var req CrossingPassengerDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid json body"})
		return
	}

	if req.BorderCrossingID == 0 || req.PassengerID == 0 {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{
			Error: "border_crossing_id and passenger_id are required",
		})
		return
	}

	if err := repository.DeletePassengerFromCrossing(req.BorderCrossingID, req.PassengerID); err != nil {
		writeJSON(w, http.StatusNotFound, APIErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, APISuccessResponse{
		Message: "passenger removed from crossing",
	})
}

// FLIGHTS

func APIFlightsListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	user, err := GetAPICurrentUser()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	flights, err := repository.GetFlightsForUser(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIErrorResponse{Error: err.Error()})
		return
	}

	response := make([]FlightListItemResponse, 0, len(flights))
	for _, flight := range flights {
		response = append(response, FlightListItemResponse{
			ID:           flight.ID,
			FlightNumber: flight.FlightNumber,
			Status:       flight.Status,
			TerminalName: flight.Terminal.Name,
			Direction:    flight.Direction,
			RouteName:    flight.RouteName,
			FlightDate:   flight.FlightDate.Format("02.01.2006 15:04"),
		})
	}

	writeJSON(w, http.StatusOK, response)
}

func APIFlightByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIErrorResponse{Error: "method not allowed"})
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/flights/")
	idStr = strings.Trim(idStr, "/")

	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIErrorResponse{Error: "invalid flight id"})
		return
	}

	flight, passengers, err := repository.GetFlightWithPassengersByID(uint(id64))
	if err != nil {
		writeJSON(w, http.StatusNotFound, APIErrorResponse{Error: "flight not found"})
		return
	}

	responsePassengers := make([]FlightPassengerResponse, 0, len(passengers))
	for _, passenger := range passengers {
		imageURL := ""
		if passenger.Passport.ImageURL != nil {
			imageURL = *passenger.Passport.ImageURL
		}

		responsePassengers = append(responsePassengers, FlightPassengerResponse{
			ID:             passenger.ID,
			FullName:       passenger.FullName,
			SeatNumber:     passenger.SeatNumber,
			Citizenship:    passenger.Passport.Citizenship,
			PassportNumber: passenger.Passport.PassportNumber,
			BirthDate:      passenger.BirthDate.Format("02.01.2006"),
			ExpiryDate:     passenger.Passport.ExpiryDate.Format("02.01.2006"),
			Description:    passenger.Passport.Description,
			PreviousTrips:  passenger.PreviousTripsCount,
			ImageURL:       imageURL,
		})
	}

	writeJSON(w, http.StatusOK, FlightDetailResponse{
		ID:           flight.ID,
		FlightNumber: flight.FlightNumber,
		Status:       flight.Status,
		TerminalName: flight.Terminal.Name,
		Direction:    flight.Direction,
		RouteName:    flight.RouteName,
		FlightDate:   flight.FlightDate.Format("02.01.2006 15:04"),
		Passengers:   responsePassengers,
	})
}
