package main

import (
	"context"
	"fmt"
	"log"
	"net/netip"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/oschwald/geoip2-golang/v2"
	_ "modernc.org/sqlite"
	//_ "github.com/go-sql-driver/mysql"
	_ "embed"
)

var DB *sqlx.DB

//go:embed sqlite.sql
var schemaSQL string

func InitDB() {
	path := getEnv("SQLITE_PATH", "ojhub.db")
	log.Printf("> Opening SQLite DB: %s", path)
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)", path)
	var err error
	DB, err = sqlx.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	// SQLite: один писатель за раз. Для эксперимента держим 1 соединение,
	// чтобы не ловить SQLITE_BUSY.
	DB.SetMaxOpenConns(1)
	DB.SetMaxIdleConns(1)
	DB.SetConnMaxLifetime(0)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := DB.PingContext(ctx); err != nil {
		log.Fatalf("Failed to open SQLite database: %v", err)
	}
	if _, err := DB.Exec(schemaSQL); err != nil {
		log.Fatalf("Failed to apply SQLite schema: %v", err)
	}
	var n int
	if err := DB.Get(&n, "SELECT count(*) FROM sqlite_master WHERE type='table'"); err != nil {
		log.Fatalf("schema check failed: %v", err)
	}
	log.Printf("> Schema applied, tables in DB: %d (schema.sql bytes: %d)", n, len(schemaSQL))
	log.Println("> Successfully opened SQLite database")
}

var GeoDb *geoip2.Reader

func InitGeoDb() {
	db, err := geoip2.Open("GeoLite2-City.mmdb")
	if err != nil {
		log.Printf("Warning: GeoLite2-City.mmdb not available, geo disabled (always Unknown/Unknown): %v", err)
		GeoDb = nil
		return
	}
	GeoDb = db
	log.Println("> GeoIP database loaded")
}

func GetCity(preIp string) ([2]string, error) {
	if GeoDb == nil {
		return [2]string{"Unknown", "Unknown"}, nil
	}
	if preIp == "127.0.0.1" {
		return [2]string{"Localhost", "CurrentPC"}, nil
	}
	ip, err := netip.ParseAddr(preIp)
	if err != nil {
		log.Printf("Warning: failed to parse ip: %v", err)
		return [2]string{"Unknown", "Unknown"}, err
	}
	record, err := GeoDb.City(ip)
	if err != nil {
		log.Printf("Warning: failed to scan ip: %v", err)
		return [2]string{"Unknown", "Unknown"}, err
	}
	if !record.HasData() {
		fmt.Println("No data found for this IP")
		return [2]string{"Unknown", "Unknown"}, nil
	}
	return [2]string{record.Country.Names.English, record.City.Names.English}, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
