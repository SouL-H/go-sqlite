package db

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Config struct {
	Path       string
}

type DB struct {
	Sqlite *gorm.DB
}

type Database interface {
	AutoMigrate(dst ...interface{}) error
	Close() error
}

func New(conf Config) (Database, error) {
	db, err := gorm.Open(sqlite.Open(conf.Path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	// WAL modu - Concurrent okuma/yazma
	db.Exec("PRAGMA journal_mode = WAL;")
	// Cache 8MB - Performans/RAM dengesi
	db.Exec("PRAGMA cache_size = -8000;")
	// Busy timeout 5s - Kilitlenme durumunda bekleme süresi
	db.Exec("PRAGMA busy_timeout = 5000;")
	sqlDB, _ := db.DB()
	// Connection pool ayarları
	sqlDB.SetMaxOpenConns(5)
	// Boşta bekleyen bağlantı sayısı
	sqlDB.SetMaxIdleConns(2)
	// Bağlantı ömrü 1 saat
	sqlDB.SetConnMaxLifetime(time.Hour)

	return &DB{Sqlite: db}, nil
}

func (db *DB) AutoMigrate(dst ...interface{}) error {
	return db.Sqlite.AutoMigrate(dst...)
}

func (db *DB) Close() error {
	sqlDB, err := db.Sqlite.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}