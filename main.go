package main

import (
	"context"
	handler "gzclp-tracker/internal/http/rest"
	"gzclp-tracker/internal/storage/firestore"
	"gzclp-tracker/internal/user"
	"log"
	"net/http"
	"os"

	firebaseAuth "gzclp-tracker/internal/auth/firebase"

	firebase "firebase.google.com/go"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/api/option"
)

// main intializes everything required for the applicaiton server to start
func main() {
	ctx := context.Background()

	serviceAccountFilePath, ok := os.LookupEnv("SERVICE_ACCOUNT_PATH")
	if !ok {
		log.Fatalf("error SERVICE_ACCOUNT_PATH env is not set")
	}

	opt := option.WithAuthCredentialsFile(option.ServiceAccount, serviceAccountFilePath)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatalf("error initializing firebase app: %v", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		log.Fatalf("error initializing firebase auth: %v", err)
	}

	db, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("error initializing firestore: %v", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing firestore client: %v", err)
		}
	}()

	auth := firebaseAuth.New(authClient)

	userRepo := firestore.NewUserRepo(db)
	userService := user.NewService(userRepo)
	h := handler.New(userService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(handler.AuthMiddleware(auth))

	r.Get("/workout", h.StartWorkout)
	r.Post("/upload", h.FinishWorkout)

	log.Println("Server running on :3000")
	if err := http.ListenAndServe(":3000", r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
