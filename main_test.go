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
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeNotOK(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList["moscow"]), 100)},
	}

	for _, v := range requests {

		url := "/cafe?city=moscow&count=" + strconv.Itoa(v.count)
		request := httptest.NewRequest("GET", url, nil)
		response := httptest.NewRecorder()

		http.HandlerFunc(mainHandle).ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		var gotLen int
		if body == "" {
			gotLen = 0
			t.Logf("body empty for count=%d", v.count)
		} else {
			gotLen = len(strings.Split(body, ","))
		}

		assert.Len(t, v.want, gotLen)
		t.Logf("count = %d: expect %d, get %d, body = %q", v.count, v.want, gotLen, body)
	}

}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {

		url := "/cafe?city=moscow&search=" + v.search
		request := httptest.NewRequest("GET", url, nil)
		response := httptest.NewRecorder()

		http.HandlerFunc(mainHandle).ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		var gotLen int
		if body == "" {
			gotLen = 0
			t.Logf("body empty for search=%s", v.search)
		} else {
			cafes := strings.Split(body, ",")
			gotLen = len(cafes)

			for _, name := range cafes {
				contain := strings.Contains(strings.ToLower(name), strings.ToLower(v.search))
				assert.True(t, contain, "name %d do not %d (search=%s)", name, v.search, v.search)
			}
		}

		assert.Len(t, v.wantCount, gotLen)
		t.Logf("search = %s: expect %d, get %d, body = %q", v.search, v.wantCount, gotLen, body)
	}
}
