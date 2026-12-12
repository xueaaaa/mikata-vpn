package remnawave

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/config"
)

type Client struct {
	httpClient *http.Client
	cfg        config.Config
	baseURL    string
	apiToken   APIToken
}

func NewClient(timeout time.Duration, cfg config.Config) (*Client, error) {
	client := &Client{
		httpClient: &http.Client{Timeout: timeout},
		cfg:        cfg,
		baseURL:    cfg.Remnawave.URL,
	}

	accessToken, err := client.LoginSuperadmin()
	if err != nil {
		return nil, err
	}

	token, err := client.IssueAPIToken(accessToken)
	if err != nil {
		return nil, err
	}
	client.apiToken = token

	return client, nil
}

func (c *Client) LoginSuperadmin() (string, error) {
	atReqData := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{c.cfg.Remnawave.AdminUsername, c.cfg.Remnawave.AdminPassword}
	atReqDataJson, err := json.Marshal(atReqData)
	if err != nil {
		return "", err
	}

	adminTokenReq, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/auth/login", bytes.NewBuffer(atReqDataJson))
	if err != nil {
		return "", err
	}
	c.interceptClientType(adminTokenReq)

	adminTokenResp, err := c.httpClient.Do(adminTokenReq)
	if err != nil {
		return "", err
	}
	defer adminTokenResp.Body.Close()

	if adminTokenResp.StatusCode != http.StatusOK {
		return "", c.handleError(adminTokenResp)
	}

	data, err := io.ReadAll(adminTokenResp.Body)
	if err != nil {
		return "", err
	}

	atRespData := struct {
		Response struct {
			AccessToken string `json:"accessToken"`
		} `json:"response"`
	}{}
	err = json.Unmarshal(data, &atRespData)
	if err != nil {
		return "", err
	}

	return atRespData.Response.AccessToken, nil
}

// IssueAPIToken returns the first valid token or creates a new one if none exist
func (c *Client) IssueAPIToken(accessToken string) (APIToken, error) {
	token, err := c.GetAPIToken(c.cfg.Remnawave.APITokenUUID, accessToken)
	if err != nil {
		return APIToken{}, err
	}

	if token.Valid() && c.cfg.Remnawave.APIToken != "" {
		token.Token = c.cfg.Remnawave.APIToken
		return token, nil
	}

	reqData := struct {
		Name          string   `json:"name"`
		ExpiresInDays int      `json:"expiresInDays"`
		Scopes        []string `json:"scopes"`
	}{
		Name:          "Token " + time.Now().UTC().Format("2006-01-02 15:04"),
		ExpiresInDays: 1,
		Scopes:        []string{"users:read", "users:write"},
	}

	reqJson, err := json.Marshal(reqData)
	if err != nil {
		return APIToken{}, err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/tokens", bytes.NewBuffer(reqJson))
	if err != nil {
		return APIToken{}, err
	}
	c.interceptAdminAuthorization(accessToken, req)
	c.interceptClientType(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return APIToken{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return APIToken{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return APIToken{}, err
	}

	var result struct {
		Response APIToken `json:"response"`
	}

	if err = json.Unmarshal(data, &result); err != nil {
		return APIToken{}, err
	}

	token = result.Response
	err = c.cfg.SaveRemnawaveToken(token.Token, token.UUID)
	if err != nil {
		return APIToken{}, err
	}

	return token, nil
}

func (c *Client) GetAPITokens(accessToken string) ([]APIToken, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/tokens", nil)
	if err != nil {
		return nil, err
	}
	c.interceptAdminAuthorization(accessToken, req)
	c.interceptClientType(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Response struct {
			Tokens []APIToken `json:"tokens"`
		} `json:"response"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result.Response.Tokens, nil
}

func (c *Client) GetAPIToken(id uuid.UUID, accessToken string) (APIToken, error) {
	tokens, err := c.GetAPITokens(accessToken)
	if err != nil {
		return APIToken{}, err
	}

	var token APIToken
	for _, t := range tokens {
		if t.UUID == id {
			token = t
		}
	}

	return token, nil
}

func (c *Client) interceptAdminAuthorization(accessToken string, request *http.Request) {
	request.Header.Add("Authorization", "Bearer "+accessToken)
}

func (c *Client) interceptClientType(request *http.Request) {
	request.Header.Add("X-Remnawave-Client-Type", "browser")
	request.Header.Add("X-Forwarded-Proto", "https")
	request.Header.Add("X-Forwarded-For", "127.0.0.1")
	request.Header.Add("Content-Type", "application/json")
}

func (c *Client) handleError(resp *http.Response) error {
	status := fmt.Sprintf("remnawave %s %s: HTTP %d", resp.Request.Method, resp.Request.URL.Path, resp.StatusCode)

	var apiErr APIError
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		return fmt.Errorf("%s: decode error response: %w", status, err)
	}

	if apiErr.ErrorCode != "" {
		status += " (" + apiErr.ErrorCode + ")"
	}
	if apiErr.Message != "" {
		status += ": " + apiErr.Message
	}
	return errors.New(status)
}
