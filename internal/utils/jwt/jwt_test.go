package jwt

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/grpc-tuzov/sso/internal/infrastructure/models"
)

func TestTokenCreateAndParse(t *testing.T) {
	user := models.User{
		ID:       1,
		Email:    "example@mail.com",
		PassHash: []byte("somehash"),
	}

	app := models.App{
		ID:     1,
		Name:   "test",
		Secret: "secret",
	}

	duration := 24 * time.Hour

	tokenStr, err := NewToken(user, app, duration)
	if err != nil {
		t.Fatal("Error generating new token", err)
	}
	t.Logf("tokenStr: %s", tokenStr)

	time.Sleep(10 * time.Second)

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte("secret"), nil
	})
	if err != nil {
		t.Fatal("Error parsing token", err)
	}

	tokenClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("Error parsing token claims")
	}

	tokenExp := tokenClaims["exp"].(float64)

	t.Logf("tokenExp: %v, deltatime: %v", tokenExp, math.Abs(tokenExp-float64(time.Now().Add(duration).Unix())))
}

func TestValiditySignatureOfToken(t *testing.T) {
	user := models.User{
		ID:       1,
		Email:    "example@mail.com",
		PassHash: []byte("somehash"),
	}

	app := models.App{
		ID:     1,
		Name:   "test",
		Secret: "valid_key",
	}

	duration := 24 * time.Hour

	tokenStr, err := NewToken(user, app, duration)
	if err != nil {
		t.Fatal("Error generating new token", err)
	}

	time.Sleep(5 * time.Second)

	_, err = jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte("invalid_key"), nil
	})

	switch {
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		// Invalid signature
		fmt.Println("Invalid signature")
	}
}

func TestExpirationOfToken(t *testing.T) {
	user := models.User{
		ID:       1,
		Email:    "example@mail.com",
		PassHash: []byte("somehash"),
	}

	app := models.App{
		ID:     1,
		Name:   "test",
		Secret: "valid_key",
	}

	duration := 3 * time.Second

	tokenStr, err := NewToken(user, app, duration)
	if err != nil {
		t.Fatal("Error generating new token", err)
	}

	time.Sleep(5 * time.Second)

	_, err = jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
		return []byte("valid_key"), nil
	})

	switch {
	case errors.Is(err, jwt.ErrTokenExpired) || errors.Is(err, jwt.ErrTokenNotValidYet):
		// Token is either expired or not active yet
		fmt.Println("Timing is everything")
	}
}
