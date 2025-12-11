package miot

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client implements MiotClient
type Client struct {
	UUID        string
	RedirectURI string
	Token       string // ServiceToken
	SSecurity   string // Session Security
	HttpClient  *http.Client
	BaseURL     string
	UserAgent   string
}

func NewClient(uuid, redirectURI string) *Client {
	return &Client{
		UUID:        uuid,
		RedirectURI: redirectURI,
		HttpClient:  &http.Client{Timeout: 30 * time.Second},
		BaseURL:     "https://api.io.mi.com/app",
		UserAgent:   "Android-7.1.1-1.0.0-ONEPLUS A3010-136-210126001",
	}
}

// Common response structure from Xiaomi Cloud
type MiotResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

// Helper to generate nonce
func generateNonce(millis int64) string {
	b := make([]byte, 12)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b) + ":" + strconv.FormatInt(millis/60000, 10)
}

func (c *Client) Init() error {
	return nil
}

func (c *Client) SetToken(token string) {
	c.Token = token
}

func (c *Client) SetSSecurity(ssecurity string) {
	c.SSecurity = ssecurity
}

// OAuthInfo includes ssecurity which is critical for signing
type OAuthInfo struct {
	AccessToken  string `json:"access_token"` // This is usually the ServiceToken
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	MacKey       string `json:"mac_key"` // Often maps to ssecurity in some contexts
}

func (c *Client) LoginWithCode(code string) (*OAuthInfo, error) {
	params := url.Values{}
	params.Set("client_id", c.UUID)
	params.Set("grant_type", "authorization_code")
	params.Set("code", code)
	params.Set("redirect_uri", c.RedirectURI)

	resp, err := c.HttpClient.PostForm("https://account.xiaomi.com/oauth2/token", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("login failed: %d", resp.StatusCode)
	}
	
	body, _ := io.ReadAll(resp.Body)
	var info OAuthInfo
	if err := json.Unmarshal(body, &info); err != nil {
		strBody := string(body)
		if strings.HasPrefix(strBody, "&&&START&&&") {
			strBody = strings.Replace(strBody, "&&&START&&&", "", 1)
			if err := json.Unmarshal([]byte(strBody), &info); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	
	c.Token = info.AccessToken
	// In standard Xiaomi OAuth, mac_key is often used as ssecurity or related derived key
	// We store it.
	c.SSecurity = info.MacKey 
	
	return &info, nil
}

// Signature generation for Xiaomi API
func (c *Client) sign(uri string, data string, nonce string) (string, error) {
	if c.SSecurity == "" {
		return "", fmt.Errorf("missing ssecurity for signing")
	}

	// SignString = POST&uri&data&nonce
	signString := strings.Join([]string{"POST", uri, data, nonce}, "&")
	
	ssec, err := base64.StdEncoding.DecodeString(c.SSecurity)
	if err != nil {
		return "", fmt.Errorf("invalid ssecurity base64: %v", err)
	}
	
	hasher := hmac.New(sha256.New, ssec)
	hasher.Write([]byte(signString))
	signature := base64.StdEncoding.EncodeToString(hasher.Sum(nil))
	
	return signature, nil
}

func (c *Client) doRequest(path string, data map[string]interface{}) ([]byte, error) {
	nonce := generateNonce(time.Now().UnixMilli())
	jsonData, _ := json.Marshal(data)
	jsonString := string(jsonData)
	
	formData := url.Values{}
	formData.Set("data", jsonString)
	
	// Generate signature
	signature, err := c.sign(path, jsonString, nonce)
	if err != nil {
		// Log warning but proceed? Or fail? 
		// If we don't have ssecurity, we can't sign.
		// For now, allow proceed if it's missing (might work for public APIs?)
		// But mostly it will fail.
		// We'll require it if token is present.
		if c.Token != "" {
			return nil, fmt.Errorf("failed to sign request: %v", err)
		}
	} else {
		formData.Set("signature", signature)
		formData.Set("_nonce", nonce)
	}
	
	req, err := http.NewRequest("POST", c.BaseURL+path, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", c.UserAgent)
	if c.Token != "" {
		req.Header.Set("Cookie", fmt.Sprintf("serviceToken=%s", c.Token))
	}

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	var mResp MiotResponse
	if err := json.NewDecoder(resp.Body).Decode(&mResp); err != nil {
		return nil, err
	}

	if mResp.Code != 0 {
		return nil, fmt.Errorf("API error: %s", mResp.Message)
	}

	return mResp.Result, nil
}

func (c *Client) GetDevices() ([]DeviceInfo, error) {
	// The standard endpoint for retrieving home devices
	data := map[string]interface{}{
		"getVirtualModel": true,
		"getHuamiDevices": 0,
	}
	
	result, err := c.doRequest("/home/device_list", data)
	if err != nil {
		return nil, err
	}
	
	var structResult struct {
		List []DeviceInfo `json:"list"`
	}
	
	if err := json.Unmarshal(result, &structResult); err != nil {
		// It might be a direct array
		var list []DeviceInfo
		if err := json.Unmarshal(result, &list); err == nil {
			return list, nil
		}
		return nil, err
	}
	
	return structResult.List, nil
}

func (c *Client) GetCameras() ([]CameraInfo, error) {
	devices, err := c.GetDevices()
	if err != nil {
		return nil, err
	}
	
	var cameras []CameraInfo
	for _, d := range devices {
		if isCamera(d.Model) {
			cameras = append(cameras, CameraInfo{DeviceInfo: d})
		}
	}
	return cameras, nil
}

func isCamera(model string) bool {
	return strings.Contains(model, "camera") || strings.Contains(model, "vison")
}

func (c *Client) GetScenes() ([]SceneInfo, error) {
	data := map[string]interface{}{} 
	result, err := c.doRequest("/scene/list", data)
	if err != nil {
		return nil, err
	}
	
	var scenes []SceneInfo
	if err := json.Unmarshal(result, &scenes); err != nil {
		return nil, err
	}
	return scenes, nil
}

func (c *Client) RefreshToken(refreshToken string) (*OAuthInfo, error) {
	params := url.Values{}
	params.Set("client_id", c.UUID)
	params.Set("grant_type", "refresh_token")
	params.Set("refresh_token", refreshToken)
	params.Set("redirect_uri", c.RedirectURI)

	resp, err := c.HttpClient.PostForm("https://account.xiaomi.com/oauth2/token", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("refresh failed: %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	strBody := string(body)
	if strings.HasPrefix(strBody, "&&&START&&&") {
		strBody = strings.Replace(strBody, "&&&START&&&", "", 1)
	}
	
	var info OAuthInfo
	if err := json.Unmarshal([]byte(strBody), &info); err != nil {
		return nil, err
	}
	
	c.Token = info.AccessToken
	// Should update ssecurity if provided
	if info.MacKey != "" {
		c.SSecurity = info.MacKey
	}
	return &info, nil
}
