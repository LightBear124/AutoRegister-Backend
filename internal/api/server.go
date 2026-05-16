package api

import (
	"net/http"

	"webapp/internal/app/handler"
	"webapp/internal/app/repository"
)

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func StartServer() error {
	if err := repository.InitDatabase(); err != nil {
		return err
	}

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// HTML pages
	mux.HandleFunc("/", handler.RootHandler)
	mux.HandleFunc("/home", handler.HomeHandler)
	mux.HandleFunc("/login", handler.LoginPageHandler)
	mux.HandleFunc("/logout", handler.LogoutHandler)

	mux.HandleFunc("/flights/", handler.FlightDetailHandler)
	mux.HandleFunc("/flights", handler.FlightsHandler)

	mux.HandleFunc("/passengers/modal/", handler.PassengerModalHandler)

	mux.HandleFunc("/request/add-passenger", handler.AddPassengerToRequestHandler)
	mux.HandleFunc("/request/allow", handler.AllowPassengerHandler)
	mux.HandleFunc("/request/deny", handler.DenyPassengerHandler)
	mux.HandleFunc("/request/delete/", handler.DeleteRequestHandler)
	mux.HandleFunc("/request/complete/", handler.CompleteRequestHandler)
	mux.HandleFunc("/request/reject/", handler.RejectRequestHandler)
	mux.HandleFunc("/request/", handler.RequestHandler)

	// API
	mux.HandleFunc("/api/users/register", handler.APIRegisterHandler)
	mux.HandleFunc("/api/users/login", handler.APILoginHandler)
	mux.HandleFunc("/api/users/logout", handler.APILogoutHandler)

	mux.HandleFunc("/api/crossings/cart", handler.APICartHandler)
	mux.HandleFunc("/api/crossings/", handler.APICrossingByIDHandler)
	mux.HandleFunc("/api/crossings", handler.APICrossingsListHandler)

	mux.HandleFunc("/api/crossing-passengers", handler.APICrossingPassengerRouter)

	mux.HandleFunc("/api/flights/", handler.APIFlightByIDHandler)
	mux.HandleFunc("/api/flights", handler.APIFlightsListHandler)

	return http.ListenAndServe(":8080", withCORS(mux))
}
