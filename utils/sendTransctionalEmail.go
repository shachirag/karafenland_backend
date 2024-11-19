package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

func SendTransactionalEmail(emailData Email) error {
	jsonData, err := json.Marshal(emailData)
	if err != nil {
		return fmt.Errorf("Failed to marshal email data: %s", err)
	}

	fmt.Println("Request JSON:")
	fmt.Println(string(jsonData))

	req, err := http.NewRequest("POST", "https://api.zeptomail.com/v1.1/email", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("Failed to create HTTP request: %s", err)
	}

	zeptomailToken := os.Getenv("ZEPTOEMAIL_TOKEN")
	if zeptomailToken == "" {
		return fmt.Errorf("ZeptoMail token is not set in environment variables")
	}
	fmt.Println(zeptomailToken)
	req.Header.Set("Authorization", "Zoho-enczapikey "+zeptomailToken)

	req.Header.Set("Content-Type", "application/json")

	reqHeaders, _ := json.Marshal(req.Header)
	fmt.Println("Request Headers:")
	fmt.Println(string(reqHeaders))
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to send HTTP request: %s", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %s", err)
	}

	// Log the response JSON
	fmt.Println("Response JSON:")
	fmt.Println(string(respBody))

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Received non-200 status code: %d", resp.StatusCode)
	}

	return nil
}

type Email struct {
	From     EmailFrom `json:"from"`
	To       []EmailTo `json:"to"`
	Subject  string    `json:"subject"`
	HTMLBody string    `json:"htmlbody"`
}

type EmailFrom struct {
	Address string `json:"address"`
	Name    string `json:"name"`
}

type EmailTo struct {
	EmailAddress EmailAddress `json:"email_address"`
}

type EmailAddress struct {
	Address string `json:"address"`
}
