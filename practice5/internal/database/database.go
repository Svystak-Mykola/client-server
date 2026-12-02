package database

import (
	"context"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"practice5/internal/config"
	"practice5/internal/model"
	"time"
)

func Open(c config.Config) (*gorm.DB, error) {
	db, e := gorm.Open(postgres.Open(c.DSN), &gorm.Config{TranslateError: true})
	if e != nil {
		return nil, e
	}
	sql, e := db.DB()
	if e != nil {
		return nil, e
	}
	sql.SetMaxOpenConns(10)
	sql.SetMaxIdleConns(5)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if e = sql.PingContext(ctx); e != nil {
		sql.Close()
		return nil, e
	}
	log.Printf("[GORM] Connected to PostgreSQL successfully (host=%s:%s, db=%s)", c.DBHost, c.DBPort, c.DBName)
	if e = db.WithContext(ctx).AutoMigrate(&model.User{}, &model.Incident{}); e != nil {
		sql.Close()
		return nil, e
	}
	log.Print("[GORM] Auto-migration completed: 'users', 'incidents' tables are up to date.")
	return db, nil
}
