package database

import (
	"log"
	"os"

	adminModel "auth_center/admin/model"
	userModel "auth_center/user/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase() {
	var err error

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=password dbname=auth_center port=5432 sslmode=disable"
	}

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Bazanyň birikdirilmegi şowsuz boldy! Ýalňyşlyk: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Bazanyň birikdirilmegi şowsuz boldy! Ýalňyşlyk: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Maglumat bazasyna birikmek mümkin däl: %v", err)
	}

	err = DB.AutoMigrate(
		&adminModel.Admin{},
		&userModel.User{},
	)
	if err != nil {
		log.Fatalf("Migrasiýa şowsuz boldy: %v", err)
	}

	log.Println("Bazanyň birikdirilmegi we migrasiýasy üstünlikli tamamlandy!")
}
