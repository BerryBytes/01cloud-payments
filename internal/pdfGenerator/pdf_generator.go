package pdfGenerator

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

// pdf requestpdf struct
type RequestPdf struct {
	body string
}

// new request to pdf function
func NewRequestPdf(body string) *RequestPdf {
	return &RequestPdf{
		body: body,
	}
}

// parsing template function
func (r *RequestPdf) ParseTemplate(templateFileName string, data interface{}) error {

	t, err := template.ParseFiles(templateFileName)
	if err != nil {
		return err
	}
	buf := new(bytes.Buffer)
	if err = t.Execute(buf, data); err != nil {
		return err
	}
	r.body = buf.String()
	return nil
}

// generate pdf function
func (r *RequestPdf) GeneratePDF(pdfPath string) error {
	t := time.Now().UnixNano()
	invoicePath := os.Getenv("INVOICE_PATH")
	if invoicePath == "" {
		invoicePath = "/data/invoices"
	}
	// write whole the body
	tmp := fmt.Sprintf("%s/cache/%d.html", invoicePath, t)
	err := os.WriteFile(tmp, []byte(r.body), 0644)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp) }()
	f, _ := os.Open(tmp)
	if f != nil {
		defer func() { _ = f.Close() }()
	}
	//wkhtmltopdf.SetPath(invoicePath + "/bin/wkhtmltopdf")
	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		return err
	}
	pdfg.AddPage(wkhtmltopdf.NewPageReader(f))

	pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)

	pdfg.Dpi.Set(300)
	err = pdfg.Create()
	if err != nil {
		return err
	}

	err = pdfg.WriteFile(pdfPath)
	if err != nil {
		return err
	}
	return nil
}
