package main

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"strings"
	"time"

	_ "embed"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/oschwald/geoip2-golang/v2"
	sqlite "modernc.org/sqlite"
)

var DB *sqlx.DB

//go:embed sqlite.sql
var schemaSQL string

func InitDB() {
	driverName := getEnv("DB_DRIVER", "sqlite")
	var err error
	switch driverName {
	case "mysql":
		dsn := getEnv("MYSQL_DSN", "")
		if dsn == "" {
			log.Fatal("DB_DRIVER=mysql, but MYSQL_DSN is empty")
		}
		cfg, perr := mysql.ParseDSN(dsn)
		if perr != nil {
			log.Fatalf("Bad MYSQL_DSN: %v", perr)
		}
		cfg.ClientFoundRows = true // RowsAffected = matched rows, as in SQLite
		log.Printf("> Opening MySQL DB: %s@%s/%s", cfg.User, cfg.Addr, cfg.DBName)
		DB, err = sqlx.Open("mysql", cfg.FormatDSN())
		if err == nil {
			DB.SetMaxOpenConns(25)
			DB.SetMaxIdleConns(5)
			DB.SetConnMaxLifetime(5 * time.Minute)
		}
	case "sqlite":
		sqlite.MustRegisterDeterministicScalarFunction("lower", 1,
			func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
				switch v := args[0].(type) {
				case string:
					return strings.ToLower(v), nil
				case []byte:
					return strings.ToLower(string(v)), nil
				default:
					return v, nil
				}
			})
		path := getEnv("SQLITE_PATH", "ojhub.db")
		log.Printf("> Opening SQLite DB: %s", path)
		dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)", path)
		DB, err = sqlx.Open("sqlite", dsn)
		if err == nil {
			DB.SetMaxOpenConns(1)
			DB.SetMaxIdleConns(1)
			DB.SetConnMaxLifetime(0)
		}
	default:
		log.Fatalf("Unknown DB_DRIVER %q (use sqlite or mysql)", driverName)
	}
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := DB.PingContext(ctx); err != nil {
		log.Fatalf("Failed to connect to %s: %v", driverName, err)
	}

	if driverName == "sqlite" {
		if _, err := DB.Exec(schemaSQL); err != nil {
			log.Fatalf("Failed to apply SQLite schema: %v", err)
		}
		var n int
		if err := DB.Get(&n, "SELECT count(*) FROM sqlite_master WHERE type='table'"); err != nil {
			log.Fatalf("schema check failed: %v", err)
		}
		log.Printf("> Schema applied, tables in DB: %d (sqlite.sql bytes: %d)", n, len(schemaSQL))
	}
	log.Printf("> Successfully opened %s database", driverName)
}

func upsert(update string, updArgs []any, insert string, insArgs []any) error {
	for try := 0; try < 2; try++ {
		res, err := DB.Exec(update, updArgs...)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
		if _, err := DB.Exec(insert, insArgs...); err == nil {
			return nil
		} else if !isDuplicate(err) {
			return err
		}
	}
	return errors.New("upsert: conflict retry exhausted")
}

func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number == 1062
	}
	var se *sqlite.Error
	if errors.As(err, &se) {
		c := se.Code()
		return c == 2067 || c == 1555 // UNIQUE / PRIMARYKEY
	}
	return false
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
