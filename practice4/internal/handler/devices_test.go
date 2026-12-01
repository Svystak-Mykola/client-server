package handler

import (
	"encoding/json"
	"net/http/httptest"
	"practice4/internal/domain"
	"practice4/internal/repository"
	"strings"
	"testing"
)

func TestCRUD(t *testing.T) {
	h := New(repository.New())
	base := "/api/v1/devices"
	body := `{"name":"Lab Sensor","ip_address":"192.168.1.52","type":"sensor","status":"online"}`
	request := func(method, path, data string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(data)))
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d", method, path, w.Code, want)
		}
		return w
	}
	w := request("POST", base, body, 201)
	var d domain.Device
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil || d.ID == "" {
		t.Fatal("invalid response")
	}
	path := base + "/" + d.ID
	request("GET", base, "", 200)
	request("GET", path, "", 200)
	request("PUT", path, strings.Replace(body, "online", "offline", 1), 200)
	if request("DELETE", path, "", 204).Body.Len() != 0 {
		t.Fatal("delete returned body")
	}
	request("GET", path, "", 404)
	request("POST", base, `{}`, 400)
}
