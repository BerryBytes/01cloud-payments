package util

import (
	"fmt"
	"io/ioutil"
	"net/smtp"
	"os"
	"strings"

	"github.com/matcornic/hermes/v2"
	"github.com/sirupsen/logrus"
)

func SendEmail(to string, subject, body, caption, link string) error {
	if to == "" {
		return fmt.Errorf("email not provided")
	}
	logoURL := os.Getenv("EMAIL_LOGO_URL")
	h := hermes.Hermes{
		Product: hermes.Product{
			Name:      "01cloud",
			Link:      os.Getenv("HOST_URL"),
			Logo:      logoURL,
			Copyright: "Copyright © 2021 BerryBytes. All rights reserved.",
		},
	}
	actions := []hermes.Action{}
	if caption != "" && link != "" {
		actions = append(actions, hermes.Action{
			Button: hermes.Button{
				Color: "#0057FA",
				Text:  caption,
				Link:  link,
			},
		})
	}
	email := hermes.Email{
		Body: hermes.Body{
			Name:    to,
			Intros:  strings.Split(body, "\n"),
			Actions: actions,
		},
	}
	emailBody, err := h.GenerateHTML(email)
	if err != nil {
		logrus.Error(err)
		return err
	}
	headers := "MIME-version: 1.0;\r\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	headers += "From: 01Cloud <" + os.Getenv("SMTP_FROM_ADDRESS") + ">\r\n"
	headers += "To: " + to + "\r\n"
	headers += "Subject: " + subject + "\r\n\r\n"
	messageBody := []byte(headers + emailBody)
	fmt.Println(headers)
	auth := smtp.PlainAuth("", os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), os.Getenv("SMTP_HOST"))
	err = smtp.SendMail(os.Getenv("SMTP_HOST")+":"+os.Getenv("SMTP_PORT"), auth, os.Getenv("SMTP_FROM_ADDRESS"), []string{to}, messageBody)
	if err != nil {
		logrus.Error(err)
		return err
	}
	return nil
}

func getMessageBody(template string) (string, error) {
	path := os.Getenv("EMAIL_TEMPLATE_PATH")
	effectivePath := path + template + ".tpl"
	body, err := ioutil.ReadFile(effectivePath)
	if err != nil {
		logrus.Error(err)
		return "", err
	}
	return string(body), nil
}

func replaceMessageBody(body string, mappedValue map[string]string) string {
	for key, value := range mappedValue {
		body = strings.ReplaceAll(body, key, value)
	}
	return body
}

func SendOutstandingPaymentEmail(userEmail string, balance float64, days float64) error {
	body, err := getMessageBody(OUTSTANDING_PAYMENT)
	if err != nil || body == "" {
		body = OUTSTANDING_PAYMENT_BODY
	}
	body = replaceMessageBody(body, map[string]string{
		"{{.balance}}": fmt.Sprintf("%.2f", -1*balance),
		"{{.days}}":    fmt.Sprintf("%d", int(days)),
	})
	return SendEmail(userEmail, "Payment Due Reminder - 01cloud", body, "Go to billing", fmt.Sprintf("%s/account#billing", os.Getenv("HOST_URL")))
}

func SendSuspendendEmail(userEmail string, balance float64) error {
	body, err := getMessageBody(SUSPENDED_EMAIL)
	if err != nil || body == "" {
		body = SUSPENDED_EMAIL_BODY
	}
	body = replaceMessageBody(body, map[string]string{
		"{{.balance}}": fmt.Sprintf("%.2f", -1*balance),
	})
	return SendEmail(userEmail, "Payment Required - 01cloud", body, "Go to billing", fmt.Sprintf("%s/account#billing", os.Getenv("HOST_URL")))
}

func SendThresholdLimitExceedEmail(userEmail string, totalCost float64, thresholdLimit uint) error {
	body, err := getMessageBody(THRESHOLD_LIMIT_EXCEED)
	if err != nil || body == "" {
		body = THRESHOLD_LIMIT_EXCEED_BODY
	}
	body = replaceMessageBody(body, map[string]string{
		"{{.totalCost}}":      fmt.Sprintf("%.2f", totalCost),
		"{{.thresholdLimit}}": fmt.Sprintf("%d", thresholdLimit),
	})
	return SendEmail(userEmail, "Payment Threshold Exceeded - 01cloud", body, "Go to billing", fmt.Sprintf("%s/account#billing", os.Getenv("HOST_URL")))
}

func SendDeletionofAllResourceEmail(userEmail string, balance float64) error {
	body, err := getMessageBody(RESOURCE_DELETION_EMAIL)
	if err != nil || body == "" {
		body = RESOURCE_DELETION_EMAIL_BODY
	}
	return SendEmail(userEmail, "Deletion of All Resources - 01cloud", body, "", "")
}

func SendTerminationReminderEmail(userEmail string, balance float64, days float64) error {
	body, err := getMessageBody(TERMINATION_REMAINDER_EMAIL)
	if err != nil || body == "" {
		body = TERMINATION_REMAINDER_EMAIL_BODY
	}
	body = replaceMessageBody(body, map[string]string{
		"{{.balance}}": fmt.Sprintf("%.2f", -1*balance),
		"{{.days}}":    fmt.Sprintf("%d", int(days)),
	})
	return SendEmail(userEmail, "Payment Due Reminder - 01cloud", body, "Go to billing", fmt.Sprintf("%s/account#billing", os.Getenv("HOST_URL")))
}
