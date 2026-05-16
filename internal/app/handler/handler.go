// internal/app/handler/handler.go
package handler

import (
	"html/template"
	"net/http"
	"strconv"

	"webapp/internal/app/repository"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

const authCookieName = "auth_user_id"

type HomePageData struct {
	CurrentUser *repository.User
	RequestID   uint
	CartCount   int
}

type LoginPageData struct {
	Error string
}

type FlightsPageData struct {
	CurrentUser *repository.User
	Flights     []repository.Flight
	RequestID   uint
	CartCount   int
}

type FlightDetailPageData struct {
	CurrentUser *repository.User
	Flight      *repository.Flight
	Passengers  []repository.Passenger
	RequestID   uint
	CartCount   int
}

type PassengerModalData struct {
	CurrentUser       *repository.User
	Passenger         *repository.Passenger
	PreviousCrossings []repository.BorderCrossingPassenger
	RequestID         uint
}

type RequestPageData struct {
	CurrentUser   *repository.User
	RequestID     uint
	FlightNumber  string
	TerminalName  string
	Status        string
	Result        string
	ApprovedCount int
	Items         []repository.BorderCrossingPassenger
}

func getCurrentUser(r *http.Request) (*repository.User, error) {
	cookie, err := r.Cookie(authCookieName)
	if err != nil {
		return nil, err
	}

	userID64, err := strconv.ParseUint(cookie.Value, 10, 64)
	if err != nil {
		return nil, err
	}

	return repository.GetUserByID(uint(userID64))
}

func requireAuth(w http.ResponseWriter, r *http.Request) (*repository.User, bool) {
	user, err := getCurrentUser(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, false
	}
	return user, true
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	_, err := getCurrentUser(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/home" {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	var requestID uint
	var cartCount int

	crossing, items, err := repository.GetDraftCrossingByCreator(user.ID)
	if err == nil && crossing != nil {
		requestID = crossing.ID
		cartCount = len(items)
	}

	data := HomePageData{
		CurrentUser: user,
		RequestID:   requestID,
		CartCount:   cartCount,
	}

	_ = templates.ExecuteTemplate(w, "home.html", data)
}

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = templates.ExecuteTemplate(w, "login.html", LoginPageData{})
		return
	}

	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	login := r.FormValue("login")
	password := r.FormValue("password")

	user, err := repository.CheckUserCredentials(login, password)
	if err != nil {
		_ = templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "Неверный логин или пароль",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    strconv.FormatUint(uint64(user.ID), 10),
		Path:     "/",
		HttpOnly: true,
	})

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   authCookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func FlightsHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/flights" {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	flights, err := repository.GetFlightsForUser(user.ID)
	if err != nil {
		http.Error(w, "Не удалось загрузить рейсы: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var requestID uint
	var cartCount int

	crossing, items, err := repository.GetDraftCrossingByCreator(user.ID)
	if err == nil && crossing != nil {
		requestID = crossing.ID
		cartCount = len(items)
	}

	data := FlightsPageData{
		CurrentUser: user,
		Flights:     flights,
		RequestID:   requestID,
		CartCount:   cartCount,
	}

	_ = templates.ExecuteTemplate(w, "flights.html", data)
}

func FlightDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/flights/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	flight, err := repository.GetFlightByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != flight.TerminalID {
		http.Error(w, "Нет доступа к этому терминалу", http.StatusForbidden)
		return
	}

	passengers, err := repository.GetPassengersByFlightID(flight.ID)
	if err != nil {
		http.Error(w, "Не удалось загрузить пассажиров: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var requestID uint
	var cartCount int

	crossing, items, err := repository.GetDraftCrossingByCreator(user.ID)
	if err == nil && crossing != nil {
		requestID = crossing.ID
		cartCount = len(items)
	}

	data := FlightDetailPageData{
		CurrentUser: user,
		Flight:      flight,
		Passengers:  passengers,
		RequestID:   requestID,
		CartCount:   cartCount,
	}

	_ = templates.ExecuteTemplate(w, "flight_detail.html", data)
}

func PassengerModalHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/passengers/modal/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	passenger, err := repository.GetPassengerByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != passenger.Flight.TerminalID {
		http.Error(w, "Нет доступа к этому пассажиру", http.StatusForbidden)
		return
	}

	previousCrossings, err := repository.GetPassengerPreviousCrossings(passenger.ID)
	if err != nil {
		http.Error(w, "Не удалось загрузить историю пересечений: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var requestID uint
	crossing, _, err := repository.GetDraftCrossingByCreator(user.ID)
	if err == nil && crossing != nil {
		requestID = crossing.ID
	}

	data := PassengerModalData{
		CurrentUser:       user,
		Passenger:         passenger,
		PreviousCrossings: previousCrossings,
		RequestID:         requestID,
	}

	_ = templates.ExecuteTemplate(w, "passenger_modal.html", data)
}

func AddPassengerToRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	passengerIDStr := r.FormValue("passenger_id")
	passengerID64, err := strconv.ParseUint(passengerIDStr, 10, 64)
	if err != nil {
		http.Redirect(w, r, "/flights", http.StatusSeeOther)
		return
	}

	if err := repository.AddPassengerToDraftCrossing(user.ID, uint(passengerID64)); err != nil {
		http.Error(w, "Не удалось добавить пассажира в заявку: "+err.Error(), http.StatusInternalServerError)
		return
	}

	backURL := r.FormValue("back_url")
	if backURL == "" {
		backURL = "/flights"
	}

	http.Redirect(w, r, backURL, http.StatusSeeOther)
}

func RequestHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/request/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	crossing, items, err := repository.GetCrossingByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к этой заявке", http.StatusForbidden)
		return
	}

	data := RequestPageData{
		CurrentUser:   user,
		RequestID:     crossing.ID,
		FlightNumber:  crossing.Flight.FlightNumber,
		TerminalName:  crossing.Terminal.Name,
		Status:        crossing.Status,
		Result:        crossing.InspectionResult,
		ApprovedCount: crossing.ApprovedCount,
		Items:         items,
	}

	_ = templates.ExecuteTemplate(w, "request.html", data)
}

func DeleteRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	idStr := r.URL.Path[len("/request/delete/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	crossing, _, err := repository.GetCrossingByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к удалению этой заявки", http.StatusForbidden)
		return
	}

	if err := repository.DeleteCrossingByID(uint(id64)); err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func CompleteRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	idStr := r.URL.Path[len("/request/complete/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	crossing, _, err := repository.GetCrossingByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к завершению этой заявки", http.StatusForbidden)
		return
	}

	var moderatorID *uint
	if user.Role == "moderator" {
		moderatorID = &user.ID
	}

	if err := repository.CompleteCrossingByID(uint(id64), moderatorID); err != nil {
		http.Error(w, "Не удалось завершить заявку: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func RejectRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	idStr := r.URL.Path[len("/request/reject/"):]
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	crossing, _, err := repository.GetCrossingByID(uint(id64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к отклонению этой заявки", http.StatusForbidden)
		return
	}

	var moderatorID *uint
	if user.Role == "moderator" {
		moderatorID = &user.ID
	}

	if err := repository.RejectCrossingByID(uint(id64), moderatorID); err != nil {
		http.Error(w, "Не удалось отклонить заявку: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func AllowPassengerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	crossingID64, err1 := strconv.ParseUint(r.FormValue("crossing_id"), 10, 64)
	passengerID64, err2 := strconv.ParseUint(r.FormValue("passenger_id"), 10, 64)
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}

	crossing, _, err := repository.GetCrossingByID(uint(crossingID64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к этой заявке", http.StatusForbidden)
		return
	}

	if err := repository.SetPassengerDecision(uint(crossingID64), uint(passengerID64), "allowed"); err != nil {
		http.Error(w, "Не удалось подтвердить пропуск: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/request/"+strconv.FormatUint(crossingID64, 10), http.StatusSeeOther)
}

func DenyPassengerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	user, ok := requireAuth(w, r)
	if !ok {
		return
	}

	crossingID64, err1 := strconv.ParseUint(r.FormValue("crossing_id"), 10, 64)
	passengerID64, err2 := strconv.ParseUint(r.FormValue("passenger_id"), 10, 64)
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}

	crossing, _, err := repository.GetCrossingByID(uint(crossingID64))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if user.Role == "operator" && user.TerminalID != nil && *user.TerminalID != crossing.TerminalID {
		http.Error(w, "Нет доступа к этой заявке", http.StatusForbidden)
		return
	}

	if err := repository.SetPassengerDecision(uint(crossingID64), uint(passengerID64), "denied"); err != nil {
		http.Error(w, "Не удалось отказать в пропуске: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/request/"+strconv.FormatUint(crossingID64, 10), http.StatusSeeOther)
}
