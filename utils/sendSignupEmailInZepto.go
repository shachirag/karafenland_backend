package utils

import (
	"fmt"
	"strings"
)

func SendEmployeePasswordEmailInZepto(email string, name string, password string) error {
	emailBody := getEmployeePasswordData()
	emailBody = strings.ReplaceAll(emailBody, "[Employee Name]", name)
	emailBody = strings.ReplaceAll(emailBody, "[Your Email]", email)
	emailBody = strings.ReplaceAll(emailBody, "[Temporary Password]", password)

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

func getEmployeePasswordData() string {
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
          <h2 style="margin-bottom: 0">Welcome to Karaffenland! Your Account Details</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Hello [Employee Name],</p>
          <p>Welcome to the Karaffenland team! Your account has been successfully set up, and you can now log in to access your tools.</p>
          <p>
            Login Details:
            <ul>
              <li><b>Username:</b> [Your Email]</li>
              <li><b>Temporary Password:</b> [Temporary Password]</li>
            </ul>
          </p>
          <p>
            Please log in using these details and reset your password at your earliest convenience for added security.
          </p>
          <p>If you have any questions, feel free to reach out.</p>
          <p>
            Best Regards,<br />
            <b>Karaffenland Admin Team</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>Karaffenland Admin Team</b>. Please do not
            reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>`
}
