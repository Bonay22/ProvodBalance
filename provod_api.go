package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// BalanceResponse описывает ответ Provod API с балансом аккаунта.
type BalanceResponse struct {
	AvailableBalance float64 `json:"availableBalance"`
	Currency         string  `json:"currency"`
	ReservedBalance  float64 `json:"reservedBalance"`
}

// provodURL — адрес эндпоинта баланса Provod API.
const provodURL = "https://api.provod.ai/v1/balance"

// envLoad загружает переменные из файла .env (если он есть) и возвращает API-ключ из PROVOD_API_KEY. Отсутствие .env не считается ошибкой.
func envLoad() (string, error) {
	// Файл .env опционален: ошибку «не существует» игнорируем.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return "", err
	}

	apiKey := os.Getenv("PROVOD_API_KEY")
	if apiKey == "" {
		return "", errors.New("PROVOD_API_KEY is not set")
	}

	return apiKey, nil
}

// apiRequest отправляет GET-запрос к apiURL с Bearer-токеном, декодирует ответ и возвращает строку вида "<availableBalance> <currency>".
func apiRequest(apiKey string, apiURL string) (string, error) {
	// Ограничиваем весь запрос (включая чтение тела) пятью секундами.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Bad status: %d", response.StatusCode)
	}

	var balance BalanceResponse

	if err := json.NewDecoder(response.Body).Decode(&balance); err != nil {
		return "", err
	}

	return fmt.Sprintf("%v %s", balance.AvailableBalance, balance.Currency), err
}

// result загружает ключ, запрашивает баланс и печатает результат в stdout.
func result() {
	apiKey, err := envLoad()
	errorCheck(err)

	finalyResult, err := apiRequest(apiKey, provodURL)
	errorCheck(err)

	fmt.Println(finalyResult)
}

// errorCheck печатает ошибку в stderr и завершает программу с кодом 1.
func errorCheck(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
