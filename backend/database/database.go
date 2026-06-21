package database

import (
	"commuter-shuttle/models"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/shuttle.db"
	}
	os.MkdirAll("./data", 0755)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	err = DB.AutoMigrate(
		&models.User{},
		&models.Route{},
		&models.Stop{},
		&models.Vehicle{},
		&models.Shift{},
		&models.Employee{},
		&models.EmployeeDemand{},
		&models.Assignment{},
		&models.WaitListEntry{},
		&models.RouteSuggestion{},
	)
	if err != nil {
		panic(fmt.Sprintf("failed to migrate database: %v", err))
	}

	log.Println("Database initialized successfully")
}
