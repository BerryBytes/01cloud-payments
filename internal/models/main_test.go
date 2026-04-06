package models

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jinzhu/gorm"
)

type TestServer struct {
	DB    *gorm.DB
	Mock  sqlmock.Sqlmock
	store Store
}

var server TestServer

func TestMain(m *testing.M) {
	Database()
	os.Exit(m.Run())
}

func Database() {
	var err error
	var db *sql.DB
	_ = os.Setenv("TestDbDriver", "postgres")
	TestDbDriver := os.Getenv("TestDbDriver")
	db, server.Mock, err = sqlmock.New()
	if err != nil {
		panic(err)
	}
	server.DB, err = gorm.Open(TestDbDriver, db)
	if err != nil {
		fmt.Printf("Cannot connect to mock %s database\n", TestDbDriver)
		log.Fatal("This is the error:", err)
	}
	server.store = NewDB(server.DB)
}

func TestMigrateDB(t *testing.T) {
	server.store.MigrateDB()
}
