package cognito

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
)

func AuthenticateUser(username, password, clientID, clientSecret string) (string, error) {
	sess := session.Must(session.NewSession())
	svc := cognitoidentityprovider.New(sess, aws.NewConfig().WithRegion("us-east-1"))

	// Calculate the SECRET_HASH if clientSecret is configured
	secretHash := CalculateSecretHash(clientID, clientSecret, username)

	input := &cognitoidentityprovider.InitiateAuthInput{
		AuthFlow: aws.String("USER_PASSWORD_AUTH"),
		AuthParameters: map[string]*string{
			"USERNAME":    aws.String(username),
			"PASSWORD":    aws.String(password),
			"SECRET_HASH": aws.String(secretHash),
		},
		ClientId: aws.String(clientID),
	}

	result, err := svc.InitiateAuth(input)
	if err != nil {
		return "", err
	}

	return *result.AuthenticationResult.IdToken, nil
}

// CalculateSecretHash generates the Cognito secret hash for secure authentication.
func CalculateSecretHash(clientID, clientSecret, username string) string {
	message := username + clientID
	key := []byte(clientSecret)

	// Create HMAC-SHA256 hasher and compute hash.
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))

	// Encode the result to Base64.
	secretHash := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return secretHash
}

func CallAppSyncAPI(idToken, graphqlEndpoint, query string) error {
	body := map[string]string{"query": query}
	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", graphqlEndpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	// Set headers for AppSync, including Authorization
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", idToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check if the request was successful
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to call AppSync API: %s", resp.Status)
	}

	return nil
}
