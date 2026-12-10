package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const (
	RemnawaveURLKey           = "REMNAWAVE_URL"
	RemnawaveAdminUsernameKey = "REMNAWAVE_ADMIN_USERNAME"
	RemnawaveAdminPasswordKey = "REMNAWAVE_ADMIN_PASSWORD"
)

func main() {
	remnawaveURL := os.Getenv(RemnawaveURLKey)
	if remnawaveURL == "" {
		fmt.Fprintf(os.Stderr, "failed to read %s from environment\n", RemnawaveURLKey)
		os.Exit(1)
	}

	remnawaveAdminUsername := os.Getenv(RemnawaveAdminUsernameKey)
	if remnawaveAdminUsername == "" {
		fmt.Fprintf(os.Stderr, "failed to read %s from environment\n", RemnawaveAdminUsernameKey)
		os.Exit(1)
	}

	remnawaveAdminPassword := os.Getenv(RemnawaveAdminPasswordKey)
	if remnawaveAdminPassword == "" {
		fmt.Fprintf(os.Stderr, "failed to read %s from environment\n", RemnawaveAdminPasswordKey)
		os.Exit(1)
	}

	statusReq, err := http.NewRequest(http.MethodGet, remnawaveURL+"/api/auth/status", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create request: %s\n", err)
		os.Exit(1)
	}
	statusReq.Header.Add("Content-Type", "application/json")
	statusReq.Header.Add("X-Forwarded-Proto", "https")
	statusReq.Header.Add("X-Forwarded-For", "127.0.0.1")

	resp, err := http.DefaultClient.Do(statusReq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to send request: %s\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "expected status 200, got %d\n", resp.StatusCode)
		os.Exit(1)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read response: %s\n", err)
		os.Exit(1)
	}

	statusResp := struct {
		Response struct {
			RegisterAllowed *bool `json:"isRegisterAllowed"`
		} `json:"response"`
	}{}

	err = json.Unmarshal(data, &statusResp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse response: %s\n", err)
		os.Exit(1)
	}

	if statusResp.Response.RegisterAllowed == nil {
		fmt.Fprintln(os.Stderr, "register is not allowed")
		os.Exit(1)
	}

	if !*statusResp.Response.RegisterAllowed {
		return
	}

	regBody := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{remnawaveAdminUsername, remnawaveAdminPassword}
	regBodyJson, err := json.Marshal(regBody)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to marshal request body: %s\n", err)
		os.Exit(1)
	}

	regReq, err := http.NewRequest(http.MethodPost, remnawaveURL+"/api/auth/register", bytes.NewBuffer(regBodyJson))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create request: %s\n", err)
		os.Exit(1)
	}
	regReq.Header.Add("Content-Type", "application/json")
	regReq.Header.Add("X-Forwarded-Proto", "https")
	regReq.Header.Add("X-Forwarded-For", "127.0.0.1")

	resp, err = http.DefaultClient.Do(regReq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to send request: %s\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Fprintf(os.Stderr, "registration failed: HTTP %d\n", resp.StatusCode)
		os.Exit(1)
	}
}
