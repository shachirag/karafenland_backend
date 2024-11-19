package utils

import (
	"fmt"
	"strings"
)

func SendForgotPasswordEmailInZepto(email string, name string, otp string) error {
	emailBody := getForgotPasswordData()
	emailBody = strings.ReplaceAll(emailBody, "[Employee Name]", name)
	emailBody = strings.ReplaceAll(emailBody, "[OTP Code]", otp)

	emailData := Email{
		From: EmailFrom{
			Address: "noreply@karaffenland.de",
			Name:    "Karaffenland",
		},
		To: []EmailTo{{
			EmailAddress: EmailAddress{
				Address: email,
			},
		}},
		Subject:  "Requested OTP",
		HTMLBody: emailBody,
	}

	err := SendTransactionalEmail(emailData)
	if err != nil {
		return fmt.Errorf("Failed to send email: %s", err)
	}

	return nil
}

func getForgotPasswordData() string {
	return `<!DOCTYPE html>
<html lang="en">

<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title></title>
  <style>
    body {
      font-family: Arial, sans-serif;
      line-height: 1.6;
      margin: 0;
      padding: 0;
    }

    table {
      width: 100%;
      max-width: 600px;
      margin: 0 auto;
    }

    th,
    td {
      padding: 10px;
      text-align: left;
      border-bottom: 1px solid #ddd;
    }

    th {
      background-color: #4caf50;
      color: white;
    }
  </style>
</head>

<body>
  <table>
    <tr>
      <td style="border: none">
        <h2 style="margin-bottom: 0">Your Karaffenland OTP for Password Reset</h2>
      </td>
    </tr>
    <tr>
      <td colspan="2" style="padding: 10px">
        <p>Hello [Employee Name],</p>
        <p>
          You recently requested to reset your Karaffenland account password. Use the OTP below to complete the reset
          process:
        </p>
        <p><b>Your OTP:</b> [OTP Code]</p>
        <p>For your security, this OTP is valid for only 20 minutes. If you did not make this request, please reach out
          to our support team immediately.</p>
        <p>
          Thank you,<br />
          <b>Karaffenland Support Team</b>
        </p>
      </td>
    </tr>
    <tr>
      <td colspan="2" style="text-align: center; padding: 15px; background-color: #f4f4f4">
        <p>
          This is a notification email from <b>Karaffenland Support Team</b>.
          Please do not reply to this email.
        </p>
      </td>
    </tr>
  </table>
</body>

</html>`
}
