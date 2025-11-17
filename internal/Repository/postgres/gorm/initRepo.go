package gorm

import (
	"fmt"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)

func NewRepo() *gorm.DB {
	connStr := fmt.Sprintf("user=%v dbname=%v password=%v host=%v port=%v sslmode=disable",
		os.Getenv("DB_USER"), os.Getenv("DB_NAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"))

	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	log.Println("Successfully connected to PostgreSQL")
	err = AutoMigrate(db)
	if err != nil {
		log.Println(err)
	}
	return db
}

func Close(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	sqlDB.Close()
}

func AutoMigrate(db *gorm.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	sqlDB, _ := db.DB()

	if err := goose.Up(sqlDB, "/migrations"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("migration successful")
	log.Println("migration successful")
	return nil
}
