package main

import (
	"embed"
	"io/fs"
	"kbtree/controllers"
	"kbtree/repository"
	"log"
	"net/http"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

//go:embed index.html
var content embed.FS

func main() {
	// Migration
	db, errs := repository.GetSqlConn()
	if errs != nil {
		log.Fatal("DB connection error:", errs)
	}
	err := db.AutoMigrate(
		&repository.Document{},
		&repository.Node{},
		&repository.Graph{},
	)
	if err != nil {
		log.Fatal("Migration error:", err)
	}
	log.Println("Database migrated successfully")

	r := mux.NewRouter()

	// Middleware to log each request
	r.Use(loggingMiddleware)

	// Routes
	r.HandleFunc("/api/v1/docs", controllers.CreateDoc).Methods("POST")
	r.HandleFunc("/api/v1/docs", controllers.GetAllDocs).Methods("GET")
	r.HandleFunc("/api/v1/docs/{id}", controllers.GetDoc).Methods("GET")
	r.HandleFunc("/api/v1/docs/{id}", controllers.DeleteDoc).Methods("DELETE")
	r.HandleFunc("/api/v1/search", controllers.SearchTree).Methods("POST")
	r.HandleFunc("/api/v1/search/ai", controllers.SearchTreeAI).Methods("POST")

	// Serve single HTML page
	r.PathPrefix("/").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(content, "index.html")
		if err != nil {
			http.Error(w, "Index not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	// CORS settings
	corsAllowed := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}), // for dev only
		handlers.AllowedMethods([]string{"GET", "POST", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	)

	log.Println("Server started at: http://127.0.0.1:8080")
	if err := http.ListenAndServe(":8080", corsAllowed(r)); err != nil {
		log.Fatal("Server error:", err)
	}
}

// loggingMiddleware logs each incoming HTTP request
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s\n", r.RemoteAddr, r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}
