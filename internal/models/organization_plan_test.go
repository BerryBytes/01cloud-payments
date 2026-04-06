package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestFindByIdOrganizationPlan(t *testing.T) {
	orgplan := OrganizationPlan{
		Name:   "test",
		Price:  200,
		Active: true,
	}

	orgplan.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "price", "active"}).AddRow(1, time.Now(), time.Now(), "testorg", 100, true))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	orgp, err := server.store.FindByIdOrganizationPlan(orgplan.ID)
	if err != nil {
		t.Errorf("this is the error getting orginization plan: %v\n", err)
		return
	}
	assert.NotNil(t, orgp)
	assert.NoError(t, err)
}
