package tests

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/golang-jwt/jwt/v5"
	ssov1 "github.com/grpc-tuzov/protos/gen/sso"
	"github.com/grpc-tuzov/sso/internal/domain/services"
	"github.com/grpc-tuzov/sso/tests/suite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	incorrectAppID = 0
	appID          = 1
	appSecret      = "test-secret"

	passDefaultLen = 10
)

func TestRegisterLogin_Login_SuccessCase(t *testing.T) {
	ctx, sc := suite.New(t)

	email := gofakeit.Email()
	password := generateRndPassword()

	regResp, err := sc.AuthClient.Register(ctx, &ssov1.RegisterRequest{
		Email:    email,
		Password: password,
	})
	require.NoError(t, err)                 // обязательная проверка (прерывание)
	assert.NotEmpty(t, regResp.GetUserId()) // не завершает сразу, ждет все следующие assert (для сбора всех ошибок)

	loginResp, err := sc.AuthClient.Login(ctx, &ssov1.LoginRequest{
		Email:    email,
		Password: password,
		AppId:    appID,
	})
	require.NoError(t, err)

	loginTime := time.Now()

	token := loginResp.GetToken()
	require.NotEmpty(t, token)

	tokenParsed, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return []byte(appSecret), nil
	})
	require.NoError(t, err)

	tokenClaims, ok := tokenParsed.Claims.(jwt.MapClaims)
	require.True(t, ok)

	assert.Equal(t, regResp.GetUserId(), int64(tokenClaims["uid"].(float64)))
	assert.Equal(t, email, tokenClaims["email"].(string))
	assert.Equal(t, appID, int(tokenClaims["app_id"].(float64)))

	const deltaSeconds = 1 // примерный промежуток междлу созданием токена и окончанием логина для проверки expiration

	assert.InDelta(t, loginTime.Add(sc.Cfg.TokenTTL).Unix(), tokenClaims["exp"].(float64), deltaSeconds)
}

func TestRegisterLogin_DuplicateEmail(t *testing.T) {
	ctx, st := suite.New(t)

	email := gofakeit.Email()

	regResp, err := st.AuthClient.Register(ctx, &ssov1.RegisterRequest{
		Email:    email,
		Password: generateRndPassword(),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, regResp.GetUserId())

	_, err = st.AuthClient.Register(ctx, &ssov1.RegisterRequest{
		Email:    email,
		Password: generateRndPassword(),
	})
	require.Error(t, err)
	require.ErrorContains(t, err, services.ErrEmailAlreadyExists.Error())
	t.Logf("email: %s, err: %v", email, err)
}

func TestRegister_FailCases(t *testing.T) {
	ctx, st := suite.New(t)

	tests := []struct {
		name        string
		email       string
		password    string
		expectedErr string
	}{
		{
			name:        "Register with Empty password",
			email:       gofakeit.Email(),
			password:    "",
			expectedErr: "password is required",
		},
		{
			name:        "Register with Empty email",
			email:       "",
			password:    generateRndPassword(),
			expectedErr: "email is required",
		},
		{
			name:        "Register with Both Empty",
			email:       "",
			password:    "",
			expectedErr: "email is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := st.AuthClient.Register(ctx, &ssov1.RegisterRequest{
				Email:    tt.email,
				Password: tt.password,
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestLogin_FailCases(t *testing.T) {
	ctx, st := suite.New(t)

	tests := []struct {
		name        string
		email       string
		password    string
		appID       int32
		expectedErr string
	}{
		{
			name:        "Login with Empty password",
			email:       gofakeit.Email(),
			password:    "",
			appID:       appID,
			expectedErr: "password is required",
		},
		{
			name:        "Login with Empty email",
			email:       "",
			password:    generateRndPassword(),
			appID:       appID,
			expectedErr: "email is required",
		},
		{
			name:        "Login with Both Empty Email or Password",
			email:       "",
			password:    "",
			appID:       appID,
			expectedErr: "email is required",
		},
		{
			name:        "Login with Non-Matching Password",
			email:       gofakeit.Email(),
			password:    generateRndPassword(),
			appID:       appID,
			expectedErr: "invalid email or password",
		},
		{
			name:        "Login without AppID",
			email:       gofakeit.Email(),
			password:    generateRndPassword(),
			appID:       incorrectAppID,
			expectedErr: "app_id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := st.AuthClient.Register(ctx, &ssov1.RegisterRequest{
				Email:    gofakeit.Email(),
				Password: generateRndPassword(),
			})
			require.NoError(t, err)

			_, err = st.AuthClient.Login(ctx, &ssov1.LoginRequest{
				Email:    tt.email,
				Password: tt.password,
				AppId:    tt.appID,
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func generateRndPassword() string {
	return gofakeit.Password(true, true, true, true, false, passDefaultLen)
}
