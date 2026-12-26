package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestAPIRequest проверяет запрос баланса через тестовый HTTP-сервер: успешный ответ, не 200-ый статус и невалидный JSON.
func TestAPIRequest(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		want       string
		wantErr    bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body:       `{"availableBalance": 123.45, "currency": "RUB", "reservedBalance": 0}`,
			want:       "123.45 RUB",
		},
		{
			name:       "unauthorized",
			statusCode: http.StatusUnauthorized,
			body:       `{"error": "unauthorized"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json",
			statusCode: http.StatusOK,
			body:       `not json`,
			wantErr:    true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("Method = %q, want %q", r.Method, http.MethodGet)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
					t.Errorf("Authorization = %q, want %q", got, "Bearer test-key")
				}
				w.WriteHeader(testCase.statusCode)
				fmt.Fprint(w, testCase.body)
			}))
			defer server.Close()

			got, err := apiRequest("test-key", server.URL)

			if testCase.wantErr {
				if err == nil {
					t.Fatalf("apiRequest() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("apiRequest() error = %v, want nil", err)
			}
			if got != testCase.want {
				t.Errorf("apiRequest() = %q, want %q", got, testCase.want)
			}
		})
	}
}

// TestEnvLoadFromEnvironment проверяет, что ключ читается из переменной окружения даже без файла .env.
func TestEnvLoadFromEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PROVOD_API_KEY", "env-key")

	got, err := envLoad()
	if err != nil {
		t.Fatalf("envLoad() error = %v, want nil", err)
	}
	if got != "env-key" {
		t.Errorf("envLoad() = %q, want %q", got, "env-key")
	}
}

// TestEnvLoadFromDotEnv проверяет чтение ключа из файла .env во временном каталоге.
func TestEnvLoadFromDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())

	old, had := os.LookupEnv("PROVOD_API_KEY")
	os.Unsetenv("PROVOD_API_KEY")
	t.Cleanup(func() {
		if had {
			os.Setenv("PROVOD_API_KEY", old)
		} else {
			os.Unsetenv("PROVOD_API_KEY")
		}
	})

	if err := os.WriteFile(".env", []byte("PROVOD_API_KEY=file-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := envLoad()
	if err != nil {
		t.Fatalf("envLoad() error = %v, want nil", err)
	}
	if got != "file-key" {
		t.Errorf("envLoad() = %q, want %q", got, "file-key")
	}
}

// TestEnvLoadEmptyKey проверяет, что пустой PROVOD_API_KEY возвращает ошибку.
func TestEnvLoadEmptyKey(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PROVOD_API_KEY", "")

	_, err := envLoad()
	if err == nil {
		t.Fatal("envLoad() error = nil, want error")
	}
}
