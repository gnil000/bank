package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	clients "gw-currency-wallet/internal/clients/grpc"
	"gw-currency-wallet/internal/handlers"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/internal/services/currency"
	"gw-currency-wallet/internal/services/notification"
	"gw-currency-wallet/internal/services/wallet"
	"gw-currency-wallet/internal/storages/entities"
	"gw-currency-wallet/internal/storages/repositories"
	utils_internal "gw-currency-wallet/internal/utils"
	"gw-currency-wallet/pkg/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	chanSize = 100
)

func TestWalletHandler_Get_Ok(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repositories.NewWalletRepoMock()
	notificator := notification.NewNotificatorMock(chanSize)
	exchange := clients.NewExchangeClientMock()
	currency_service := currency.NewCurrencyService(exchange)
	wallet_service := wallet.NewWalletService(repo, currency_service, notificator)
	handler := handlers.NewWalletHandler(wallet_service)

	expected_balance := models.GetBalanceResponse{
		Balance: models.Balance{
			USD: 100,
			RUB: 1,
			EUR: 200,
		},
	}
	expected_wallet := entities.Wallet{
		ID:     uuid.New(),
		UserID: uuid.New(),
		USD:    100,
		RUB:    1,
		EUR:    200,
	}
	user := models.User{
		ID:       expected_wallet.UserID,
		Username: "my-username",
		Password: "my-password",
	}

	repo.On("FindByUserID", mock.Anything, user.ID).Run(func(args mock.Arguments) {
		repo.ReturnedResult = expected_wallet
	}).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/balance", bytes.NewBuffer(nil))

	ctx := utils.ContextWithRequestID(context.TODO(), "some-req-id")
	ctx = utils_internal.ContextWithUser(ctx, user)
	c.Request = c.Request.WithContext(ctx)

	handler.Get(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := models.GetBalanceResponse{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, expected_balance, resp)
}

func TestWalletHandler_Deposit_Ok(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repositories.NewWalletRepoMock()
	notificator := notification.NewNotificatorMock(chanSize)
	exchange := clients.NewExchangeClientMock()
	currency_service := currency.NewCurrencyService(exchange)
	wallet_service := wallet.NewWalletService(repo, currency_service, notificator)
	handler := handlers.NewWalletHandler(wallet_service)

	expected_balance := models.DepositBalanceResponse{
		Balance: models.Balance{
			USD: 300,
			RUB: 1,
			EUR: 200,
		},
	}
	expected_wallet := entities.Wallet{
		ID:     uuid.New(),
		UserID: uuid.New(),
		USD:    300,
		RUB:    1,
		EUR:    200,
	}
	user := models.User{
		ID:       expected_wallet.UserID,
		Username: "my-username",
		Password: "my-password",
	}
	request := models.DepositBalanceRequest{
		Amount:   200,
		Currency: "USD",
	}

	repo.On("DepositUpdate", mock.Anything, user.ID, request.Amount, request.Currency).Run(func(args mock.Arguments) {
		repo.ReturnedResult = expected_wallet
	}).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, err := json.Marshal(request)
	require.NoError(t, err)
	c.Request, _ = http.NewRequest("POST", "/wallet/deposit", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	ctx := utils.ContextWithRequestID(context.TODO(), "some-req-id")
	ctx = utils_internal.ContextWithUser(ctx, user)
	c.Request = c.Request.WithContext(ctx)

	handler.Deposit(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := models.DepositBalanceResponse{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, expected_balance, resp)
}

func TestWalletHandler_Withdraw_Ok(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repositories.NewWalletRepoMock()
	notificator := notification.NewNotificatorMock(chanSize)
	exchange := clients.NewExchangeClientMock()
	currency_service := currency.NewCurrencyService(exchange)
	wallet_service := wallet.NewWalletService(repo, currency_service, notificator)
	handler := handlers.NewWalletHandler(wallet_service)

	expected_balance := models.WithdrawBalanceResponse{
		Balance: models.Balance{
			USD: 100,
			RUB: 1,
			EUR: 200,
		},
	}
	expected_wallet := entities.Wallet{
		ID:     uuid.New(),
		UserID: uuid.New(),
		USD:    100,
		RUB:    1,
		EUR:    200,
	}
	user := models.User{
		ID:       expected_wallet.UserID,
		Username: "my-username",
		Password: "my-password",
	}
	request := models.WithdrawBalanceRequest{
		Amount:   200,
		Currency: "USD",
	}

	repo.On("WithdrawUpdate", mock.Anything, user.ID, request.Amount, request.Currency).Run(func(args mock.Arguments) {
		repo.ReturnedResult = expected_wallet
	}).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, err := json.Marshal(request)
	require.NoError(t, err)
	c.Request, _ = http.NewRequest("POST", "/wallet/withdraw", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	ctx := utils.ContextWithRequestID(context.TODO(), "some-req-id")
	ctx = utils_internal.ContextWithUser(ctx, user)
	c.Request = c.Request.WithContext(ctx)

	handler.Withdraw(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := models.WithdrawBalanceResponse{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, expected_balance, resp)
}

func TestWalletHandler_Exchange_Ok(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := repositories.NewWalletRepoMock()
	notificator := notification.NewNotificatorMock(chanSize)
	exchange := clients.NewExchangeClientMock()
	currency_service := currency.NewCurrencyService(exchange)
	wallet_service := wallet.NewWalletService(repo, currency_service, notificator)
	handler := handlers.NewWalletHandler(wallet_service)

	expected_balance := models.CurrencyExchangeResponse{
		Amount: 10000,
		Balance: models.Balance{
			USD: 0,
			RUB: 2,
			EUR: 200,
		},
	}
	expected_wallet := entities.Wallet{
		ID:     uuid.New(),
		UserID: uuid.New(),
		USD:    0,
		RUB:    2,
		EUR:    200,
	}
	user := models.User{
		ID:       expected_wallet.UserID,
		Username: "my-username",
		Password: "my-password",
	}
	request := models.CurrencyExchangeRequest{
		Amount: 100,
		From:   "USD",
		To:     "RUB",
	}
	var rate float32 = 100
	repo.On("ExchangeUpdate", mock.Anything, user.ID, request.Amount, rate, request.From, request.To).Run(func(args mock.Arguments) {
		repo.ReturnedResult = expected_wallet
	}).Return(nil)
	exchange.On("GetExchangeRateForCurrency", mock.Anything, request.From, request.To).Run(func(args mock.Arguments) {
	}).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, err := json.Marshal(request)
	require.NoError(t, err)
	c.Request, _ = http.NewRequest("POST", "/exchange", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	ctx := utils.ContextWithRequestID(context.TODO(), "some-req-id")
	ctx = utils_internal.ContextWithUser(ctx, user)
	c.Request = c.Request.WithContext(ctx)

	handler.Exchange(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := models.CurrencyExchangeResponse{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, expected_balance, resp)
}
