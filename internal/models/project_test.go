package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestFindAllByUser(t *testing.T) {
	sub := Subscription{
		Name:   "test",
		Price:  200,
		Active: true,
	}

	user := User{
		FirstName: "sugam",
		LastName:  "lama",
	}

	project := Project{
		Name:           "testproj",
		ProjectCode:    "abc",
		Region:         "testregion",
		Image:          "prg.jpeg",
		UserID:         1,
		User:           &user,
		Subscription:   &sub,
		SubscriptionID: 1,
	}
	startdate := time.Now()
	enddate := time.Now().AddDate(1, 1, 1)
	project.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "project_code", "region", "image", "user_id", "subscription_id"}).AddRow(1, time.Now(), time.Now(), "testproj", "abc", "testregion", "prg.jepg", 1, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	tproject, err := server.store.FindAllByUser(project.User.ID, startdate, enddate)
	if err != nil {
		t.Errorf("this is the error getting project: %v\n", err)
		return
	}
	assert.NotNil(t, tproject)
	assert.NoError(t, err)
}
