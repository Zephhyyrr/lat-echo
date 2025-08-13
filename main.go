package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/zephhyyrr/lat-echo/db"
	"github.com/zephhyyrr/lat-echo/handlers"
	"github.com/zephhyyrr/lat-echo/logger"
	"github.com/zephhyyrr/lat-echo/middlewares"
	"github.com/zephhyyrr/lat-echo/services"
	"github.com/zephhyyrr/lat-echo/stores"
	"go.uber.org/zap"
)

func main() {
	// 1. Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system environment variables")
	}

	// 2. Ambil environment variables
	GO_ENV := os.Getenv("GO_ENV")
	DATABASE_URL := os.Getenv("DATABASE_URL")
	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "8888"
	}

	// 3. Validasi DATABASE_URL
	if DATABASE_URL == "" {
		log.Fatal("❌ DATABASE_URL is not set. Please set it in your .env file or environment variables.")
	}
	fmt.Println("✅ Using DATABASE_URL:", DATABASE_URL)

	// 4. Setup logger
	if err := logger.New(); err != nil {
		log.Fatal(err)
	}

	// 5. Koneksi ke database
	dbConn, err := db.New(GO_ENV == "development")
	if err != nil {
		logger.Fatal("❌ Failed to connect to the database", zap.Error(err))
	}
	defer dbConn.Close()

	// 6. Setup Echo
	e := handlers.Echo()

	// 7. Dependency Injection
	store := stores.New(dbConn)
	service := services.New(store)
	handler := handlers.New(service)

	// 8. Middleware JWT
	jwtCheck, err := middlewares.JwtMiddleware()
	if err != nil {
		logger.Fatal("❌ Failed to set JWT middleware", zap.Error(err))
	}

	// 9. Routes
	handlers.SetDefault(e)
	handlers.SetApi(e, handler, jwtCheck)

	// 10. Start Server
	logger.Fatal("❌ Failed to start server", zap.Error(e.Start(":"+PORT)))
}
