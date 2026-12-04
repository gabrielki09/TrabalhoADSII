package cors

import (
	"net/http"
)

var allowedOrigins = map[string]bool{
	"http://localhost:5174": true,
	"http://localhost:9000": true,
	"http://127.0.0.1:9000": true,
	"http://localhost:9090": true,
	"http://127.0.0.1:9090": true,
	"http://127.0.0.1:5500": true,
	"http://127.0.0.1:5000": true,

	// vercel app front
	"https://oriental-systems-front-482l1fbz5-gabrielk09s-projects.vercel.app": true,
	"https://oriental-systems-front.vercel.app":                                true,
	"https://oriental-systems-front.vercel.app/adm":                            true,
	"https://oriental-systems-front.vercel.app/main":                           true,
}

func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
		w.Header().Set("Access-Control-Max-Age", "600")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
