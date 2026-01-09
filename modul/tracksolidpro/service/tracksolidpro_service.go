package tracksolidpro_service

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"ijro-nazorat/config"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Client – TracksolidPro API bilan ishlash uchun asosiy struktura
type Client struct {
	appKey    string
	appSecret string
	baseURL   string
	token     string
	expiresAt time.Time // Token qachon tugashi
}

// NewClient – Yangi client yaratadi (.env dan kalitlarni oladi)
func NewClient() *Client {
	return &Client{
		appKey:    config.TracksolidProAppKey,
		appSecret: config.TracksolidProSecret,
		baseURL:   config.TracksolidProURL, // masalan: https://hk-open.tracksolidpro.com/route/rest
	}
}

// generateSign – Imzo (signature) yaratadi
// Qoida: barcha parametrlar alfabet bo‘yicha saralanadi → key + value birlashtiriladi → oxiriga appSecret qo‘shiladi → MD5 → uppercase
func (c *Client) generateSign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v != "" { // Bo‘sh qiymatlarni o‘tkazib yuboramiz
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString(params[k])
	}
	sb.WriteString(c.appSecret) // Oxiriga secret

	hash := md5.Sum([]byte(sb.String()))
	return strings.ToUpper(fmt.Sprintf("%x", hash))
}

// getToken – Access token oladi yoki yangilaydi
// Hozirgi rasmiy method: jimi.oauth.token.get
func (c *Client) getToken() (string, error) {
	// Agar token hali amal qilsa – qaytarib beramiz
	if c.token != "" && time.Now().Before(c.expiresAt) {
		return c.token, nil
	}

	params := map[string]string{
		"method":      "jimi.oauth.token.get", // ⚠️ Muhim o‘zgartirish: oauth
		"app_key":     c.appKey,
		"v":           "1.0", // Yangi docsda 1.0 tavsiya etiladi
		"format":      "json",
		"sign_method": "md5",
		"timestamp":   strconv.FormatInt(time.Now().Unix()*1000, 10), // millisekund
	}

	params["sign"] = c.generateSign(params)

	// map[string]string → url.Values ga o‘tkazamiz
	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}

	resp, err := http.PostForm(c.baseURL, values)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if code, ok := result["code"].(float64); ok && code != 0 {
		msg := result["message"].(string)
		return "", fmt.Errorf("token olishda xato (code %v): %s", code, msg)
	}

	res := result["result"].(map[string]interface{})
	c.token = res["access_token"].(string)
	// expires_in odatda 7200 sekund (2 soat), lekin xavfsizligi uchun 50 daqiqa oldin yangilaymiz
	c.expiresAt = time.Now().Add(50 * time.Minute)

	return c.token, nil
}

// Call – Istalgan API ni chaqiradi
func (c *Client) Call(method string, extraParams map[string]string) (map[string]interface{}, error) {
	token, err := c.getToken()
	{
		if err != nil {
			return nil, err
		}
	}

	params := map[string]string{
		"method":       method,
		"access_token": token,
		"app_key":      c.appKey,
		"v":            "1.0",
		"format":       "json",
		"sign_method":  "md5",
		"timestamp":    strconv.FormatInt(time.Now().Unix()*1000, 10),
	}

	// Qo‘shimcha parametrlarni qo‘shamiz (masalan imei, begin_time va h.k.)
	for k, v := range extraParams {
		params[k] = v
	}

	params["sign"] = c.generateSign(params)

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}

	resp, err := http.PostForm(c.baseURL, values)
	{
		if err != nil {
			return nil, err
		}
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	var result map[string]interface{}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if code, ok := result["code"].(float64); ok && code != 0 {
		msg := result["message"].(string)
		return nil, fmt.Errorf("API xato (code %v): %s", code, msg)
	}

	return result["result"].(map[string]interface{}), nil
}

// Misol funksiyalar
func (c *Client) GetDevices() (map[string]interface{}, error) {
	return c.Call("jimi.user.device.list", nil)
}

func (c *Client) GetLocation(imei string) (map[string]interface{}, error) {
	return c.Call("jimi.device.location.get", map[string]string{"imei": imei})
}

func (c *Client) GetDeviceDetail(imei string) (map[string]interface{}, error) {
	return c.Call("jimi.track.device.detail", map[string]string{"imei": imei})
}

func (c *Client) GetTrack(imei string, beginTime, endTime int64) (map[string]interface{}, error) {
	return c.Call("jimi.track.device.track.get", map[string]string{
		"imei":       imei,
		"begin_time": strconv.FormatInt(beginTime*1000, 10), // millisekund
		"end_time":   strconv.FormatInt(endTime*1000, 10),
	})
}
