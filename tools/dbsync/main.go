package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

var tables = []string{
	"actions", "alarms", "comments", "devices", "droppass", "forumPosts",
	"forums", "gdpsSubs", "gdpses", "guides", "joinlog", "likes", "logger",
	"news", "points", "pollCustomAnswers", "pollVotes", "pushs", "soowners",
	"users", "vacans", "vacsApplies", "wikiTemplates", "wikis",
	"wikisoowners", "works",
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func openMySQL() *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&timeout=30s",
		getEnv("SQL_USER", "root"), getEnv("SQL_PASSWD", "gdpshelper"),
		getEnv("SQL_HOST", "localhost"), getEnv("SQL_PORT", "3306"),
		getEnv("SQL_DB", "cfmotru_ojhub"))
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("mysql open: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("mysql ping: %v", err)
	}
	return db
}

func openSQLite(path string) *sql.DB {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("sqlite open: %v", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		log.Fatalf("sqlite ping: %v", err)
	}
	return db
}

func quote(kind, name string) string {
	if kind == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}

func count(db *sql.DB, kind, table string) int64 {
	var n int64
	if err := db.QueryRow("SELECT COUNT(*) FROM " + quote(kind, table)).Scan(&n); err != nil {
		return -1
	}
	return n
}

func copyTable(src *sql.DB, srcKind string, dst *sql.DB, dstKind, table string, truncate bool) error {
	rows, err := src.Query("SELECT * FROM " + quote(srcKind, table))
	if err != nil {
		return fmt.Errorf("select: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	qcols := make([]string, len(cols))
	for i, c := range cols {
		qcols[i] = quote(dstKind, c)
	}
	verb := "INSERT OR REPLACE INTO"
	if dstKind == "mysql" {
		verb = "REPLACE INTO"
	}
	insert := fmt.Sprintf("%s %s (%s) VALUES (%s)", verb, quote(dstKind, table),
		strings.Join(qcols, ","), strings.TrimSuffix(strings.Repeat("?,", len(cols)), ","))

	tx, err := dst.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if truncate {
		if _, err := tx.Exec("DELETE FROM " + quote(dstKind, table)); err != nil {
			return fmt.Errorf("truncate: %w", err)
		}
	}
	stmt, err := tx.Prepare(insert)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				vals[i] = string(b) // MySQL text protocol отдаёт []byte
			}
		}
		if _, err := stmt.Exec(vals...); err != nil {
			return fmt.Errorf("insert: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func main() {
	from := flag.String("from", "mysql", "источник: mysql или sqlite (приёмник — противоположный)")
	sqlitePath := flag.String("sqlite", getEnv("SQLITE_PATH", "ojhub.db"), "путь к файлу SQLite")
	schema := flag.String("schema", "", "SQL-файл схемы для SQLite-приёмника (например sqlite.sql)")
	truncate := flag.Bool("truncate", false, "очистить таблицу приёмника перед копированием")
	flag.Parse()

	var src, dst *sql.DB
	var srcKind, dstKind string
	switch *from {
	case "mysql":
		srcKind, dstKind = "mysql", "sqlite"
		src, dst = openMySQL(), openSQLite(*sqlitePath)
	case "sqlite":
		srcKind, dstKind = "sqlite", "mysql"
		src, dst = openSQLite(*sqlitePath), openMySQL()
	default:
		log.Fatalf("-from должен быть mysql или sqlite")
	}
	defer src.Close()
	defer dst.Close()

	log.Printf("> %s -> %s (truncate=%v)", srcKind, dstKind, *truncate)

	if *schema != "" && dstKind == "sqlite" {
		b, err := os.ReadFile(*schema)
		if err != nil {
			log.Fatalf("read schema: %v", err)
		}
		if _, err := dst.Exec(string(b)); err != nil {
			log.Fatalf("apply schema: %v", err)
		}
		log.Println("> schema applied")
	}

	failed := 0
	for _, t := range tables {
		start := time.Now()
		if err := copyTable(src, srcKind, dst, dstKind, t, *truncate); err != nil {
			log.Printf("!! %-18s FAIL: %v", t, err)
			failed++
			continue
		}
		s, d := count(src, srcKind, t), count(dst, dstKind, t)
		mark := "ok"
		if s != d {
			mark = "COUNT MISMATCH"
		}
		log.Printf("   %-18s src=%d dst=%d  %s  (%s)", t, s, d, mark, time.Since(start).Round(time.Millisecond))
	}
	if failed > 0 {
		log.Fatalf("таблиц с ошибками: %d", failed)
	}
	log.Println("> done")
}
