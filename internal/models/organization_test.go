package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestFindByUserOrganization(t *testing.T) {
	orgplan := OrganizationPlan{
		Name:   "test",
		Price:  200,
		Active: true,
	}
	user := User{
		FirstName: "sugam",
		LastName:  "lama",
	}

	org := Organization{
		Name:               "testorg",
		Description:        "test description",
		Domain:             "www.google.com",
		Image:              "org.jpeg",
		UserID:             1,
		User:               &user,
		OrganizationPlanID: 1,
		OrganizationPlan:   &orgplan,
	}
	startdate := time.Now()
	enddate := time.Now().AddDate(1, 1, 1)
	org.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "domain", "image", "user_id", "organization_plan_id"}).AddRow(1, time.Now(), time.Now(), "testorg", "test description", "www.google.com", "org.jepg", 1, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	torg, err := server.store.FindByUserOrganization(org.User.ID, startdate, enddate)
	if err != nil {
		t.Errorf("this is the error getting orginization: %v\n", err)
		return
	}
	assert.NotNil(t, torg)
	assert.NoError(t, err)
}
