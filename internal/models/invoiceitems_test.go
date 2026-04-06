package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestSaveInvoiceItems(t *testing.T) {
	invoiceitems := InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	invoiceitems.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	invoiceitems0, err := server.store.CreateInvoiceItems(invoiceitems)
	if err != nil {
		t.Errorf("this is the error getting the Invoice Items: %v\n", err)
		return
	}
	_, err = server.store.CreateInvoiceItems(InvoiceItems{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, invoiceitems0.InvoiceID, invoiceitems.InvoiceID)
	assert.Equal(t, invoiceitems0.Particular, invoiceitems.Particular)
	assert.Equal(t, invoiceitems0.Rate, invoiceitems.Rate)
	assert.Equal(t, invoiceitems0.Total, invoiceitems.Total)

}

func TestFindAllInvoiceItems(t *testing.T) {
	var testinvoiceitemss []InvoiceItems
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 1, "proj1", 500, 10, 1000, time.Now(), time.Now()))
	testinvoiceitemss, err = server.store.FindAllInvoiceItems()
	if err != nil {
		t.Errorf("this is the error getting the invoice items: %v\n", err)
		return
	}
	_, err = server.store.FindAllInvoiceItems()
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, len(testinvoiceitemss), 1)
}

func TestFindInvoiceItemsByID(t *testing.T) {
	invoiceitems := InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	invoiceitems.ID = 1
	invoice := Invoice{
		Title:        "Invoice for June",
		Remarks:      "test",
		UserID:       1,
		StartDate:    time.Now(),
		EndDate:      time.Now().AddDate(1, 1, 1),
		SubTotal:     100,
		DeductAmount: 13,
		TotalCost:    113,
		DeductionID:  1,
		IsPaid:       true,
	}
	invoice.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id",
		"deduct_amount", "total_cost", "is_paid"}).AddRow(1, time.Now(), time.Now(), invoice.Title, invoice.UserID, invoice.DeductAmount,
		invoice.TotalCost, invoice.IsPaid))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 1, "proj1", 500, 10, 1000, time.Now(), time.Now()))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	invoiceitems0, err := server.store.FindByIdInvoiceItems(invoiceitems.ID)
	if err != nil {
		t.Errorf("this is the error getting one user: %v\n", err)
		return
	}
	assert.Equal(t, invoiceitems0.ID, invoiceitems.ID)
}

//	func TestFindInvoiceItemsByUserID(t *testing.T) {
//		invoiceitems := InvoiceItems{
//			InvoiceID:  1,
//			UserID:     1,
//			Particular: "proj",
//			Rate:       10,
//			Days:       4,
//			Total:      200,
//		}
//		invoiceitems.ID = 1
//		server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 1, "proj1", 500, 10, 1000, time.Now(), time.Now()))
//		server.Mock.ExpectCommit()
//		server.Mock.MatchExpectationsInOrder(false)
//		invoiceitems0, err := server.store.FindByInvoiceIdInvoiceItems(invoiceitems.ID, invoiceitems.UserID)
//		if err != nil {
//			t.Errorf("this is the error getting one user: %v\n", err)
//			return
//		}
//		assert.Equal(t, invoiceitems0.ID, invoiceitems.ID)
//		//assert.Equal(t, invoiceitems0.Country, invoiceitems.Country)
//		// assert.Equal(t, invoiceitems0.State, invoiceitems.State)
//		// assert.Equal(t, invoiceitems0.City, invoiceitems.City)
//		// assert.Equal(t, invoiceitems0.Street, invoiceitems.Street)
//		// assert.Equal(t, invoiceitems0.Postal_Code, invoiceitems.Postal_Code)
//		// assert.Equal(t, invoiceitems0.Promocode, invoiceitems.Promocode)
//	}
func TestFindAllInvoiceItemsByUser(t *testing.T) {
	var testinvoiceitemss []InvoiceItems
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 1, 1, "proj1", 500, 10, 1000, time.Now(), time.Now()))
	testinvoiceitemss, err = server.store.FindByInvoiceIdInvoiceItems(1, 1)

	if err != nil {
		t.Errorf("this is the error getting the invoice items: %v\n", err)
		return
	}
	assert.Equal(t, len(testinvoiceitemss), 1)
}

func TestUpdateInvoiceItems(t *testing.T) {
	invoiceitems := InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, invoiceitems.InvoiceID, invoiceitems.Particular, invoiceitems.Rate, invoiceitems.Days, invoiceitems.Total, time.Now(), time.Now()))
	server.Mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE`)).WillReturnResult(sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 2, "proj1", 500, 10, 1000, time.Now(), time.Now()))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	invoiceitems.ID = 1
	updatedInvoice, err := server.store.UpdateInvoiceItems(invoiceitems)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	assert.Equal(t, updatedInvoice.UserID, invoiceitems.UserID)
	assert.Equal(t, updatedInvoice.Total, invoiceitems.Total)
}

func TestDeleteInvoiceItems(t *testing.T) {
	invoiceitems := InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "invoice_id", "particular", "rate", "days", "total", "created_at", "updated_at"}).AddRow(1, 1, "proj1", 500, 10, 1000, time.Now(), time.Now()))
	server.Mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE`)).WillReturnResult(sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	id, err := server.store.DeleteInvoiceItems(invoiceitems.ID)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	assert.Equal(t, int64(id), int64(1))
}
