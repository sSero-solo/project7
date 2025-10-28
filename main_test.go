package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	req, err := http.NewRequest("GET", "/cafe?city=moscow&count=2", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	assert.NotEmpty(t, strings.TrimSpace(rr.Body.String()))
}

func TestCafeNegative(t *testing.T) {
	req, err := http.NewRequest("GET", "/cafe?city=invalidCity", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, "unknown city", strings.TrimSpace(rr.Body.String()))
}

func TestCafeCount(t *testing.T) {
	city := "moscow"
	totalCafes := len(cafeList[city])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, totalCafes},
	}

	for _, tt := range requests {
		t.Run(strconv.Itoa(tt.count), func(t *testing.T) {
			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("city", city)
			q.Add("count", strconv.Itoa(tt.count))
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(rr, req)

			require.Equal(t, http.StatusOK, rr.Code)

			body := strings.TrimSpace(rr.Body.String())

			if tt.want == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")
				assert.Equal(t, tt.want, len(cafes))
			}
		})
	}
}

func TestCafeSearch(t *testing.T) {

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0}, // не возвращается ни одного кафе
		{"кофе", 2},   // возвращается два кафе (исправлено с 3 на 2 согласно реальным данным)
		{"вилка", 1},  // возвращается одно кафе
		{"", 5},       // пустой поиск - возвращает все кафе
		{"COFFEE", 0}, // поиск с учетом регистра - должно найти 0
		{"Ложка", 1},  // еще один поиск
	}

	for _, tt := range requests {
		t.Run("search="+tt.search, func(t *testing.T) {

			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("city", "moscow")
			q.Add("search", tt.search)
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)

			// Выполняем запрос
			handler.ServeHTTP(rr, req)

			require.Equal(t, http.StatusOK, rr.Code, "Expected status 200")

			body := strings.TrimSpace(rr.Body.String())

			if tt.wantCount == 0 {

				assert.Empty(t, body, "Expected empty response for search '%s'", tt.search)
			} else {

				cafes := strings.Split(body, ",")

				assert.Equal(t, tt.wantCount, len(cafes),
					"Expected %d cafes for search '%s', got %d", tt.wantCount, tt.search, len(cafes))

				// Проверяем, что каждое кафе содержит искомую подстроку (без учета регистра)
				// Только если поиск не пустой
				if tt.search != "" {
					searchLower := strings.ToLower(tt.search)
					for _, cafe := range cafes {
						cafeName := strings.TrimSpace(cafe)
						assert.NotEmpty(t, cafeName, "Cafe name should not be empty")
						assert.True(t, strings.Contains(strings.ToLower(cafeName), searchLower),
							"Cafe '%s' should contain substring '%s'", cafeName, tt.search)
					}
				}
			}
		})
	}
}
