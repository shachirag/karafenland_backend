package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func ForgotPasswordEmailBodyText(otp string) *string {
	s := fmt.Sprintf(`## Otp for Reset Password

Please use the 6-digit OTP below to reset your password.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Karafenland Team***`, otp)

	return aws.String(s)
}

func ForgotPasswordEmailBodyHtml(otp string, name string) *string {
	s := `<!DOCTYPE html>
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

</html>
`
	s = strings.ReplaceAll(s, "[Employee Name]", name)
	s = strings.ReplaceAll(s, "[OTP Code]", otp)
	str := aws.String(s)
	return str
}
