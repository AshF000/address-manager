// package main

// import (
// 	"log"
// 	"net/http"

// 	"address-manager/backend/config"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	db, err := config.ConnectDatabase()
// 	if err != nil {
// 		log.Fatal("Database connection failed:", err)
// 	}
// 	defer db.Close()

// 	log.Println("Database connected successfully!")

// 	router := gin.Default()

// 	router.GET("/ashfiq", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{
// 			"status":  "ok",
// 			"message": "Backend and database are running",
// 		})
// 	})

// 	router.Run(":8080")
// }

// package main

// import (
// 	"errors"
// 	"log"
// 	"net/http"

// 	"address-manager/backend/config"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-migrate/migrate/v4"
// 	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
// 	_ "github.com/golang-migrate/migrate/v4/source/file"
// )

// func main() {
// 	migrationURL := "pgx5://address_user:dev_password_123@localhost:5432/address_manager?sslmode=disable"

// 	m, err := migrate.New("file://migrations", migrationURL)
// 	if err != nil {
// 		log.Fatal("Migration initialization failed:", err)
// 	}

// 	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
// 		log.Fatal("Migration failed:", err)
// 	}

// 	log.Println("Database migrations completed!")
// 	m.Close()

// 	db, err := config.ConnectDatabase()
// 	if err != nil {
// 		log.Fatal("Database connection failed:", err)
// 	}
// 	defer db.Close()

// 	log.Println("Database connected successfully!")

// 	router := gin.Default()

// 	router.GET("/ashfiq", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{
// 			"status":  "ok",
// 			"message": "Backend and database are running",
// 		})
// 	})

// 	router.Run(":8080")
// }

package main

import (
	"errors"
	"log"
	"net/http"

    "github.com/gin-contrib/cors"

	"address-manager/backend/config"
	"address-manager/backend/handlers"

	"address-manager/backend/middleware"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	migrationURL := "pgx5://address_user:dev_password_123@localhost:5432/address_manager?sslmode=disable"

	m, err := migrate.New("file://migrations", migrationURL)
	if err != nil {
		log.Fatal("Migration initialization failed:", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Database migrations completed!")
	m.Close()

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("Database connected successfully!")

	router := gin.Default()

    router.Use(cors.New(cors.Config{
    AllowOrigins: []string{
        "http://localhost:5173",
    },
    AllowMethods: []string{
        "GET",
        "POST",
        "PUT",
        "DELETE",
        "OPTIONS",
    },
    AllowHeaders: []string{
        "Origin",
        "Content-Type",
        "Authorization",
    },
}))

	authHandler := &handlers.AuthHandler{
		DB: db,
	}

	router.GET("/ashfiq", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Backend and database are running",
		})
	})

	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)

	router.GET("/api/auth/me", middleware.AuthMiddleware(), func(c *gin.Context) {
		userID, _ := c.Get("userID")

		c.JSON(http.StatusOK, gin.H{
			"message": "Authentication successful!",
			"user_id": userID,
		})
	})

	addressHandler := &handlers.AddressHandler{
		DB: db,
	}

	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	protected.POST("/addresses", addressHandler.Create)
	protected.GET("/addresses", addressHandler.GetAll)
	protected.GET("/addresses/:id", addressHandler.GetOne)
	protected.PUT("/addresses/:id", addressHandler.Update)
	protected.DELETE("/addresses/:id", addressHandler.Delete)

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Server failed:", err)
	}
}
