package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestFindSubscription(t *testing.T) {
	sub := Subscription{
		Name:   "test",
		Price:  200,
		Active: true,
	}
	sub.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "price", "active"}).AddRow(1, time.Now(), time.Now(), "test", 100, true))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	tsub, err := server.store.FindSubscription(sub.ID)
	if err != nil {
		t.Errorf("this is the error getting subscription: %v\n", err)
		return
	}
	suba := Subscription{}
	_, err = server.store.FindSubscription(suba.ID)
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.NotNil(t, tsub)
	assert.NoError(t, err)
}
