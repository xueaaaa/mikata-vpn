package remnawave

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"
)

func TestCreateExistingUser(t *testing.T) {
	orderID := uuid.UUID{1, 2, 3}
	username := base64.RawURLEncoding.EncodeToString(orderID[:])
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"message":"already exists"}`)
	})
	mux.HandleFunc("GET /api/users/by-username/"+username, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing API token")
		}
		fmt.Fprint(w, `{"response":{"id":12,"subscriptionUrl":"https://vpn.test/12"}}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	client := Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
		apiToken:   APIToken{Token: "test", ExpireAt: time.Now().Add(time.Hour)},
	}

	id, url, err := client.CreateUser(orderID, 10, time.Now().Add(24*time.Hour), 42, 2)
	if err != nil {
		t.Fatal(err)
	}
	if id != 12 || url != "https://vpn.test/12" {
		t.Fatalf("unexpected subscription: %d, %s", id, url)
	}
}
