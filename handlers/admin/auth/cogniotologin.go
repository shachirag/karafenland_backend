package auth

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"karafenland_backend/graph/model"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cognitoidentityprovider"
)

func CognitoLogin(ctx context.Context) (*model.Response, error) {
	username := "chiragsharma75757@gmail.com"
	password := "Chirag@123"
	clientID := "7qk7gq42b59mdqb9hqi01ub8in"
	clientSecret := "13b7ni15fv8q738tjrok37t3a7apidgrqc7j04fam0akg50lmasj"
	graphqlEndpoint := "https://gisfka2mavawbh2khyfbjwrgfu.appsync-api.us-east-1.amazonaws.com/graphql"
	query := `query MyQuery {
		getBooks(isn: "123") {
			title
			publisher
			publishedDate
			authors
		}
	}`

	idToken, err := AuthenticateUser(username, password, clientID, clientSecret)
	if err != nil {
		return nil, fmt.Errorf("error authenticating: %v", err)
	}

	fmt.Printf("ID Token: %s\n", idToken)

	err = CallAppSyncAPI(idToken, graphqlEndpoint, query)
	if err != nil {
		return nil, fmt.Errorf("error calling AppSync API: %v", err)
	}

	return &model.Response{
		Message: "AppSync API called successfully!",
	}, nil
}

func CalculateSecretHash(clientID, clientSecret, username string) string {
	message := username + clientID
	key := []byte(clientSecret)

	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))

	secretHash := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return secretHash
}

func AuthenticateUser(username, password, clientID, clientSecret string) (string, error) {
	sess := session.Must(session.NewSession())
	svc := cognitoidentityprovider.New(sess, aws.NewConfig().WithRegion("us-east-1"))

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

	fmt.Printf("Authentication Result: %+v\n", result)

	return *result.AuthenticationResult.IdToken, nil
}

func CallAppSyncAPI(idToken, graphqlEndpoint, query string) error {
	body := map[string]string{"query": query}
	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", graphqlEndpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", idToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Printf("AppSync API Response Status: %s\n", resp.Status)

	responseData, _ := io.ReadAll(resp.Body)
	fmt.Printf("AppSync API Response Body: %s\n", string(responseData))

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to call AppSync API: %s", resp.Status)
	}

	return nil
}
