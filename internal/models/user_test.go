package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestFindAllUser(t *testing.T) {
	var user []User
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "first_name", "last_name", "email", "company",
			"image"}).AddRow(11, time.Now(), time.Now(), "test", "testl", "test@email", "comp",
			"test.jpeg"))

	user, err = server.store.FindAllUser()
	if err != nil {
		t.Errorf("this is the error getting the invoice items: %v\n", err)
		return
	}
	_, err = server.store.FindAllUser()
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, len(user), 1)
}

func TestFindUserByID(t *testing.T) {
	usr := User{
		FirstName: "Sugam",
		LastName:  "Lama",
	}
	usr.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "first_name", "last_name", "email", "company",
			"image"}).AddRow(11, time.Now(), time.Now(), "test", "testl", "test@email", "comp",
			"test.jpeg"))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	tsub, err := server.store.FindUserByID(usr.ID)
	if err != nil {
		t.Errorf("this is the error getting user: %v\n", err)
		return
	}
	assert.NotNil(t, tsub)
	assert.NoError(t, err)
}
