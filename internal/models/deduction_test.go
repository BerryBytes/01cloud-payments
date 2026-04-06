package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestDeductionCreate(t *testing.T) {
	deduction := Deduction{
		Name:      "aa",
		Value:     11,
		IsPercent: true,
		Country:   "Nepal",
	}
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	saved, err := server.store.CreateDeduction(deduction)
	if err != nil {
		t.Errorf("this is the error getting the PromoCode: %v\n", err)
		return
	}
	_, err = server.store.CreateDeduction(Deduction{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, saved.Name, deduction.Name)
	assert.Equal(t, saved.Value, deduction.Value)
	assert.Equal(t, saved.IsPercent, deduction.IsPercent)
	assert.Equal(t, saved.Country, deduction.Country)
}

func TestDeduction_FindAll(t *testing.T) {
	type Query struct {
		page          uint64
		size          uint64
		query         string
		sortColunm    string
		sortDirection string
	}
	q := Query{
		query: "hello",
	}
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "aa", 11, true, "Nepal"))
	pc, c, err := server.store.FilterDeduction(q.page, q.size, q.query, q.sortColunm, q.sortDirection)
	if err != nil {
		t.Errorf("this is the error getting the deduction: %v\n", err)
		return
	}
	qe := Query{}
	_, _, err = server.store.FilterDeduction(qe.page, qe.size, qe.query, qe.sortColunm, qe.sortDirection)
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, len(pc), 1)
	assert.Equal(t, c, int64(0))
}

func TestDeduction_Find(t *testing.T) {
	deduction := Deduction{
		Name:      "aa",
		Value:     11,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "aa", 11, true, "Nepal"))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByIdDeduction(deduction.ID)
	if err != nil {
		t.Errorf("this is the error getting one deduction: %v\n", err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
}

func TestDeduction_FindCountry(t *testing.T) {
	deduction := Deduction{
		Name:      "aa",
		Value:     11,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "aa", 11, true, "Nepal"))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByCountryDeduction(deduction.Country)
	if err != nil {
		t.Errorf("this is the error getting one deduction: %v\n", err)
		return
	}
	ded := Deduction{}
	_, err = server.store.FindByCountryDeduction(ded.Country)
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
}

func TestDeduction_Delete(t *testing.T) {
	deduction := Deduction{
		Name:      "aa",
		Value:     11,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "aa", 11, true, "Nepal"))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	isDeleted, err := server.store.DeleteDeduction(deduction.ID)
	if err != nil {
		t.Errorf("this is the error deleting the user: %v\n", err)
		return
	}

	assert.Equal(t, isDeleted, int64(1))
}

func TestDeduction_Update(t *testing.T) {
	deduction := Deduction{
		Name:      "aa",
		Value:     11,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "aa", 11, true, "Nepal"))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), "bis", 112, true, "Nepal"))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	upc, err := server.store.UpdateDeduction(deduction)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	_, err = server.store.UpdateDeduction(Deduction{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, upc.Name, deduction.Name)
	assert.Equal(t, upc.Value, deduction.Value)
	assert.Equal(t, upc.IsPercent, deduction.IsPercent)
	assert.Equal(t, upc.Country, deduction.Country)
}
