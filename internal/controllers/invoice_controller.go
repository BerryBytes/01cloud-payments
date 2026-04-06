package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	u "github.com/BerryBytes/01cloud-payments/internal/pdfGenerator"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"io/ioutil"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// GetInvoice godoc
// @Summary Get Invoice
// @Description Get list of invoice
// @Tags Invoice
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param datestart path string true "Invoice datestart"
// @Param dateend path string true "Invoice dateend"
// @Param save path string true "Invoice save"
// @Success 201 {object} doc.Invoice
// @Router /payment/invoice [get]
func (server *Server) GetInvoice(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	firstday := r.URL.Query().Get("datestart")
	lastday := r.URL.Query().Get("dateend")
	var datestart time.Time
	var dateend time.Time
	if firstday == "" {
		datestart = getDefaultStartDate(server.DB, uint(userID), time.Now())
	} else {
		datestart, err = time.Parse("2006-01-02", firstday)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
	}
	if lastday == "" {
		dateend = getDefaultEndDate()
	} else {
		dateend, err = time.Parse("2006-01-02", lastday)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
	}
	saveTitle := ""
	save := r.URL.Query().Get("save")
	if save == "true" {
		saveTitle = fmt.Sprintf("Invoice for %s %d", dateend.Month().String(), dateend.Day())
	}

	invoice, err := calculateInvoice(server.DB, uint(userID), datestart, dateend, saveTitle)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, invoice)
		return
	}
	invoiceResponse, err := CreateInvoiceResponse(invoice)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    invoiceResponse,
		Success: 1,
		Message: "Success",
	})
}

func getDefaultEndDate() time.Time {
	t := time.Now()
	dates := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, -1, 0, time.UTC)
	return dates
}

func getDefaultStartDate(db models.Store, userId uint, now time.Time) time.Time {
	datestart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	invoice, err := db.FindByUserIdLastPaidInvoice(userId)
	if err != nil {
		return datestart
	}
	ed := invoice.EndDate
	if ed.Month() == datestart.Month() && ed.Year() == datestart.Year() {
		datestart = time.Date(ed.Year(), ed.Month(), ed.Day()+1, 0, 0, 0, 0, time.UTC)
	}
	return datestart
}

func round(num float64) float64 {
	return math.Round(num*100) / 100
}

func calculateInvoice(db models.Store, userID uint, datestart, dateend time.Time, saveTitle string) (*models.Invoice, error) {
	if dateend.Before(datestart) {
		return &models.Invoice{
			UserID:       userID,
			StartDate:    datestart,
			EndDate:      dateend,
			TotalCost:    0,
			InvoiceItems: []models.InvoiceItems{},
		}, nil
	}
	projectReceived, err := db.FindAllByUser(userID, datestart, dateend)
	if err != nil {
		return nil, err
	}
	orgReceived, err := db.FindByUserOrganization(userID, datestart, dateend)
	if err != nil {
		return nil, err
	}
	if len(projectReceived) == 0 && len(orgReceived) == 0 {
		return &models.Invoice{
			UserID:    userID,
			StartDate: datestart,
			EndDate:   dateend,
			TotalCost: 0,
		}, nil
	}
	var total float64
	invoiceItems := []models.InvoiceItems{}
	for _, project := range projectReceived {
		createdyear, createdmonth, _ := project.CreatedAt.Date()
		yearnow, monthnow, _ := dateend.Date()
		subscriptionReceived, _ := db.FindSubscription(uint(project.SubscriptionID))
		projectPrice := subscriptionReceived.Price
		projectStartDate := datestart
		projectEndDate := dateend
		lastdayMonth := time.Date(dateend.Year(), dateend.Month()+1, 1, 0, 0, -1, 0, time.UTC)
		//GetTotal
		if projectStartDate.Day() < project.CreatedAt.Day() && createdyear == yearnow && createdmonth == monthnow {
			if project.DeletedAt != nil && projectEndDate.Day() > project.DeletedAt.Day() {
				projectStartDate = project.CreatedAt
				projectEndDate = *project.DeletedAt
			} else {
				projectStartDate = project.CreatedAt
			}
		}
		if project.DeletedAt != nil && project.DeletedAt.Year() == yearnow && project.DeletedAt.Month() == monthnow {
			projectEndDate = *project.DeletedAt
		}
		if project.CreatedAt.After(projectEndDate) {
			continue
		}
		if project.CreatedAt.After(projectStartDate) {

			projectStartDate = project.CreatedAt
			if project.DeletedAt != nil {
				if project.DeletedAt.Before(projectEndDate) {
					projectEndDate = *project.DeletedAt
				}
			}
		}
		if project.CreatedAt.Before(projectStartDate) {
			if project.DeletedAt != nil {
				if project.DeletedAt.Before(projectEndDate) {
					projectEndDate = *project.DeletedAt
				}
			}
		}
		sleepHours := getProjectSleepHours(db, project.ID, projectStartDate, projectEndDate, project.Active)
		effectiveTime := int((projectEndDate.Sub(projectStartDate).Hours() - float64(sleepHours) + 1) / 24)
		if projectEndDate.Sub(projectStartDate).Hours() < 24.0 {
			effectiveTime = 0
		}
		cost := float64(projectPrice) * float64(effectiveTime) / float64(lastdayMonth.Day())
		invoiceItem := models.InvoiceItems{}
		invoiceItem.UserID = userID
		invoiceItem.Particular = "Project - " + project.Name
		invoiceItem.Days = uint(effectiveTime)
		invoiceItem.Rate = float64(projectPrice)
		invoiceItem.Total = round(cost)
		invoiceItems = append(invoiceItems, invoiceItem)
		total = total + cost
		if item := CalculateDatatransfer(project, subscriptionReceived, uint(effectiveTime)); item != nil {
			invoiceItems = append(invoiceItems, *item)
			total += item.Total
		}
	}

	for _, organization := range orgReceived {
		createdyear, createdmonth, _ := organization.CreatedAt.Date()
		yearnow, monthnow, _ := dateend.Date()
		subscriptionReceived, _ := db.FindByIdOrganizationPlan(uint(organization.OrganizationPlanID))
		organizationPrice := subscriptionReceived.Price
		organizationStartDate := datestart
		organizationEndDate := dateend
		lastdayMonth := time.Date(dateend.Year(), dateend.Month()+1, 1, 0, 0, -1, 0, time.UTC)
		//GetTotal
		if organizationStartDate.Day() < organization.CreatedAt.Day() && createdyear == yearnow && createdmonth == monthnow {
			if organization.DeletedAt != nil && organizationEndDate.Day() > organization.DeletedAt.Day() {
				organizationStartDate = organization.CreatedAt
				organizationEndDate = *organization.DeletedAt
			} else {
				organizationStartDate = organization.CreatedAt
			}
		}
		if organization.DeletedAt != nil && organization.DeletedAt.Year() == yearnow && organization.DeletedAt.Month() == monthnow {
			organizationEndDate = *organization.DeletedAt
		}
		if organization.CreatedAt.After(organizationEndDate) {
			continue
		}
		if organization.CreatedAt.After(organizationStartDate) {

			organizationStartDate = organization.CreatedAt
			if organization.DeletedAt != nil {
				if organization.DeletedAt.Before(organizationEndDate) {
					organizationEndDate = *organization.DeletedAt
				}
			}
		}
		if organization.CreatedAt.Before(organizationStartDate) {
			if organization.DeletedAt != nil {
				if organization.DeletedAt.Before(organizationEndDate) {
					organizationEndDate = *organization.DeletedAt
				}
			}
		}
		effectiveTime := int((organizationEndDate.Sub(organizationStartDate).Hours() + 1) / 24)
		if organizationEndDate.Sub(organizationStartDate).Hours() < 24.0 {
			effectiveTime = 0
		}
		cost := float64(organizationPrice) * float64(effectiveTime) / float64(lastdayMonth.Day())
		invoiceItem := models.InvoiceItems{}
		invoiceItem.UserID = userID
		invoiceItem.Particular = "Organization - " + organization.Name
		invoiceItem.Days = uint(effectiveTime)
		invoiceItem.Rate = float64(organizationPrice)
		invoiceItem.Total = round(cost)
		invoiceItems = append(invoiceItems, invoiceItem)
		total = total + cost
	}

	//deduction
	paymentsettings, _ := db.FindByUserIDPaymentSetting(userID)
	deductions, _ := db.FindByCountryDeduction(paymentsettings.Country)
	//promocode
	var appliedDiscount float64
	var promocodeData models.PromoCode
	if paymentsettings.Promocode != "" {
		promocodeData, _ = db.FindByPromoCode(paymentsettings.Promocode)
		if promocodeData.IsPercent {
			appliedDiscount = float64(promocodeData.Discount) * total / float64(100)
		}
	} else if util.GetBoolValue(paymentsettings.EnableDiscount) {
		if paymentsettings.DiscountIsPercent {
			appliedDiscount = float64(paymentsettings.Discount) * total / float64(100)
		} else {
			appliedDiscount = paymentsettings.Discount
		}
	}
	if appliedDiscount > total {
		appliedDiscount = total
	}
	appliedTotal := total - appliedDiscount
	appliedVAT := float64(deductions.Value) * appliedTotal / float64(100)
	finalTotal := appliedTotal + appliedVAT
	invoice := &models.Invoice{}
	invoice.UserID = userID
	invoice.StartDate = datestart
	invoice.EndDate = dateend
	invoice.DeductionID = deductions.ID
	invoice.PromoCodeID = promocodeData.ID
	invoice.PromoAmount = round(appliedDiscount)
	invoice.DeductAmount = round(appliedVAT)
	invoice.SubTotal = round(total)
	invoice.TotalCost = round(finalTotal)
	invoice.InvoiceItems = invoiceItems
	if deductions.ID > 0 {
		invoice.Deduction = &deductions
	}
	if promocodeData.ID > 0 {
		invoice.PromoCode = &promocodeData
	}
	if len(saveTitle) > 0 && invoice.TotalCost > 0 {
		invoice.Title = saveTitle
		invoiceSaved, err := db.CreateInvoice(*invoice)
		if err != nil {
			return nil, err
		}
		invoice.ID = invoiceSaved.ID
		//if err = generatePdf(db, *invoice); err != nil {
		//  fmt.Printf("Error in generating pdf :: %v", err)
		//}
	}
	return invoice, nil
}

// GetInvoiceById godoc
// @Summary Get Invoice by id
// @Description Get Invoice by id
// @Tags Invoice
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param id path int true "Invoice id"
// @Success 200 {object} doc.Invoice
// @Router /payment/invoice/{id} [get]
func (server *Server) GetInvoiceById(w http.ResponseWriter, r *http.Request) {
	_, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataReceived, err := server.DB.FindByIdInvoice(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	invoiceResponse, err := CreateInvoiceResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    invoiceResponse,
		Success: 1,
		Message: "Success",
	})
}

// GetInvoices godoc
// @Summary Invoices of 01cloud for admin
// @Description Invoices of 01cloud for admin
// @Tags Invoice
// @Accept  json
// @Produce  json
// @Param status path string true "Status"
// @Param user_id path string true "User ID"
// @Param startdate path string true "Start Date"
// @Param enddate path string true "End Date"
// @Param size path string true "Size"
// @Param page path string true "Page"
// @Param search path string true "Search"
// @Param sort-column path string true "Sort-Column"
// @Param sort-Direction path string true "Sort-Direction"
// @Success 200 {array} doc.Invoice
// @Router  /payment/invoices [get]
func (server *Server) GetFilterInvoice(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	userID, _ := strconv.ParseUint(r.URL.Query().Get("user_id"), 10, 32)
	size, _ := strconv.ParseUint(r.URL.Query().Get("size"), 10, 32)
	page, _ := strconv.ParseUint(r.URL.Query().Get("page"), 10, 32)
	search := r.URL.Query().Get("search")
	sortColumn := r.URL.Query().Get("sort-column")
	sortDirection := r.URL.Query().Get("sort-direction")
	startdate := r.URL.Query().Get("startdate")
	enddate := r.URL.Query().Get("endate")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if sortColumn == "" {
		sortColumn = "id"
	}
	if sortDirection == "" {
		sortDirection = "desc"
	}
	datas, totalInvoice, err := server.DB.FilterInvoiceByStatus(userID, page, size, status, startdate, enddate, search, sortColumn, sortDirection)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, &map[string]interface{}{
			"count": totalInvoice.Count,
			"data":  datas,
		})
	}
	invoiceDatas := []doc.Invoice{}
	for _, data := range datas {
		invoice, err := CreateInvoiceResponse(&data)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		invoiceDatas = append(invoiceDatas, *invoice)
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    invoiceDatas,
		Count:   totalInvoice.Count,
		Success: 1,
		Message: "Success",
		Total:   totalInvoice,
	})
}

// UpdateInvoice godoc
// @Summary Update a Invoice
// @Description Update a Invoice with the input payload
// @Tags Invoice
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param id path int true "Invoice id"
// @Param body body doc.Invoice true "Update Invoice"
// @Success 200 {object} doc.Invoice
// @Router /payment/invoice/{id} [put]
func (server *Server) UpdateInvoice(w http.ResponseWriter, r *http.Request) {
	_, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data, err := server.DB.FindByIdInvoice(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	err = json.Unmarshal(body, &data)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataUpdated, err := server.DB.UpdateInvoice(data)
	if err != nil {
		//formattedError := formaterror.FormatError(err.Error())
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataUpdated)
		return
	}
	invoiceResponse, err := CreateInvoiceResponse(&dataUpdated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    invoiceResponse,
		Success: 1,
		Message: "Success",
	})
}

// DeleteInvoice godoc
// @Summary Delete a Invoice
// @Description Delete a Invoice with the input payload
// @Param x-user-id header integer true "x-user-id"
// @Tags Invoice
// @Accept  json
// @Produce  json
// @Param id path int true "Invoice id"
// @Success 204 {object} doc.Invoice
// @Router /payment/invoice/{id} [delete]
func (server *Server) DeleteInvoice(w http.ResponseWriter, r *http.Request) {
	_, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	_, err = server.DB.DeleteInvoice(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusNoContent, "")
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) GenerateInvoicePdf(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	invoice, err := server.DB.FindByIdInvoice(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if err = generatePdf(server.DB, invoice); err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, invoice)
		return
	}
	invoiceResponse, err := CreateInvoiceResponse(&invoice)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    invoiceResponse,
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) DownloadInvoice(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	token := r.URL.Query().Get("token")
	if token == "" {
		responses.ERROR(w, http.StatusUnauthorized, errors.New("token not provided"))
		return
	}
	var invoice models.Invoice
	if pid == 0 {
		inv, _ := calculateInvoice(server.DB, uint(uid), getDefaultStartDate(server.DB, uint(uid), time.Now()), getDefaultEndDate(), "")
		invoice = *inv
	} else {
		invoice, err = server.DB.FindByIdInvoice(uint(pid))
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
	}
	if int64(invoice.UserID) != uid {
		responses.ERROR(w, http.StatusUnauthorized, errors.New("not your invoice"))
		return
	}
	invoicePath := os.Getenv("INVOICE_PATH")
	if invoicePath == "" {
		invoicePath = "/data/invoices"
	}
	outputPath := fmt.Sprintf("%s/%d/invoice-%d.pdf", invoicePath, invoice.UserID, invoice.ID)
	stat, err := os.Stat(outputPath)
	if os.IsNotExist(err) || pid == 0 {
		if err = generatePdf(server.DB, invoice); err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
	}
	w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(stat.Name()))
	w.Header().Set("Cache-Control", "no-cache, private, max-age=0")
	w.Header().Set("Content-Type", "application/pdf")
	http.ServeFile(w, r, outputPath)
}

func generatePdf(db models.Store, invoice models.Invoice) error {
	user, err := db.FindUserByID(invoice.UserID)
	if err != nil {
		return err
	}
	paymentsetting, _ := db.FindByUserIDPaymentSetting(invoice.UserID)
	invoiceItems := invoice.InvoiceItems
	invoiceDate := invoice.CreatedAt
	startDate := invoice.StartDate
	endDate := invoice.EndDate
	createdDate := invoiceDate.Format("2006-01-02")
	if invoiceDate.IsZero() {
		createdDate = time.Now().Format("2006-01-02")
	}
	startedDate := startDate.Format("2006-01-02")
	endedDate := endDate.Format("2006-01-02")
	req := u.NewRequestPdf("")
	//html template path
	invoicePath := os.Getenv("INVOICE_PATH")
	if invoicePath == "" {
		invoicePath = "/data/invoices"
	}
	userPath := fmt.Sprintf("%s/%d", invoicePath, invoice.UserID)
	_, err = os.Stat(userPath)
	if os.IsNotExist(err) {
		errDir := os.MkdirAll(userPath, 0755)
		if errDir != nil {
			//log.Fatal(err)
			return errDir
		}
	}
	//path for download pdf
	outputPath := fmt.Sprintf("%s/%d/invoice-%d.pdf", invoicePath, invoice.UserID, invoice.ID)
	templatePath := invoicePath + "/sample/invoice.html"
	if invoice.Deduction == nil {
		invoice.Deduction = &models.Deduction{
			Description: "Invoice is automatically generated on 1st day of every month.",
		}
	}
	//html template data
	templateData := struct {
		CreatedDate  string
		StartedDate  string
		EndedDate    string
		Name         string
		Company      string
		InvoiceID    uint
		Street       string
		City         string
		PostalCode   string
		State        string
		Country      string
		InvoiceItems []models.InvoiceItems
		SubTotal     float64
		Promo        string
		PromoAmt     float64
		Deduct       string
		DeductAmt    float64
		Total        float64
		Footer       string
	}{
		CreatedDate:  createdDate,
		StartedDate:  startedDate,
		EndedDate:    endedDate,
		Name:         user.FirstName + " " + user.LastName,
		Company:      user.Company,
		InvoiceID:    invoice.ID,
		Street:       paymentsetting.Street,
		City:         paymentsetting.City,
		PostalCode:   paymentsetting.PostalCode,
		State:        paymentsetting.State,
		Country:      paymentsetting.Country,
		InvoiceItems: invoiceItems,
		SubTotal:     invoice.SubTotal,
		PromoAmt:     invoice.PromoAmount,
		DeductAmt:    invoice.DeductAmount,
		Total:        invoice.TotalCost,
		Footer:       invoice.Deduction.Description,
	}
	if invoice.PromoAmount > 0 {
		if invoice.PromoCode != nil {
			templateData.Promo = fmt.Sprintf("Discount - %s (%d%%)", invoice.PromoCode.Title, invoice.PromoCode.Discount)
		} else {
			if paymentsetting.DiscountIsPercent && util.GetBoolValue(paymentsetting.EnableDiscount) {
				templateData.Promo = fmt.Sprintf("Discount (%.0f%%)", paymentsetting.Discount)
			} else {
				templateData.Promo = fmt.Sprintf("Discount ($%.2f)", paymentsetting.Discount)
			}
		}
	}
	if invoice.DeductAmount > 0 && invoice.Deduction != nil {
		templateData.Deduct = fmt.Sprintf("%s (%d%%)", invoice.Deduction.Name, invoice.Deduction.Value)
	}
	if err := req.ParseTemplate(templatePath, templateData); err != nil {
		return err
	}
	if err = req.GeneratePDF(outputPath); err != nil {
		return err
	}
	return nil
}

func CalculateDatatransfer(project models.Project, subscriptionReceived models.Subscription, effectiveTime uint) *models.InvoiceItems {
	var extraPrice, usagePrice float64
	var data, subData map[string]interface{}
	if project.UsageQuota.RawMessage == nil {
		return nil
	}
	err := json.Unmarshal(project.UsageQuota.RawMessage, &data)
	if err != nil {
		return nil
	}
	dp, ok := data["data_transfer"]
	if !ok {
		return nil
	}
	dataTransfer, ok := dp.(string)
	if !ok {
		return nil
	}
	usageDataTransfer, _ := strconv.ParseUint(dataTransfer, 10, 64)
	if usageDataTransfer < subscriptionReceived.DataTransfer {
		return nil
	}
	err = json.Unmarshal(subscriptionReceived.PriceList.RawMessage, &subData)
	if err != nil {
		return nil
	}
	sp, ok := subData["data_transfer"]
	if !ok {
		return nil
	}
	usagePrice = sp.(float64)
	extraData := usageDataTransfer - subscriptionReceived.DataTransfer
	extraPrice = float64(extraData/1024) * usagePrice
	return &models.InvoiceItems{
		UserID:     uint(project.UserID),
		Particular: "DataTransfer - " + project.Name,
		Days:       effectiveTime,
		Rate:       float64(usagePrice),
		Total:      round(extraPrice),
	}
}

func CreateInvoiceResponse(invoice *models.Invoice) (*doc.Invoice, error) {
	invoiceResponse := doc.Invoice{}
	invoiceBytes, _ := json.Marshal(invoice)
	err := json.Unmarshal(invoiceBytes, &invoiceResponse)
	if err != nil {
		return nil, err
	}
	return &invoiceResponse, nil
}

func getProjectSleepHours(db models.Store, pid uint, startDate, endDate time.Time, projectActive bool) int {
	duration := 0
	usages, err := db.GetProjectUsageHistory(pid, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return duration
	}
	if len(usages) == 0 {
		if !projectActive {
			duration = int(endDate.Sub(startDate).Hours())
		}
		return duration
	}
	for _, data := range usages {
		if data.IsOperational {
			endDate = data.CreatedAt
			if usages[len(usages)-1].ID == data.ID {
				dur := int(endDate.Sub(startDate).Hours())
				duration += dur
			}
			continue
		}
		dur := int(endDate.Sub(data.CreatedAt).Hours())
		duration += dur
	}
	return duration
}
