package server

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

// データサーバー（アイテムを作る AI）への中継。
// traP の入口は2台あり、片方がデータサーバーへの道を知らずに 404 を返すことがある。
// ゲームサーバーの口はどちらの入口でも通るので、ブラウザからの合成もここを通し、失敗したら数回やり直す。

const dataBaseURL = "https://online-data.trap.games/api"

func requestData(method, path string, body []byte) (int, []byte, error) {
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(150*attempt) * time.Millisecond)
		}
		req, err := http.NewRequest(method, dataBaseURL+path, bytes.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("User-Agent", "BilliardIo-GameServer/1.0")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		// 毎回つなぎ直して、別の入口に当たるようにする
		req.Close = true
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("data server: %s", resp.Status)
			continue
		}
		return resp.StatusCode, data, nil
	}
	return 0, nil, lastErr
}

func proxyTo(method, path string) echo.HandlerFunc {
	return func(c echo.Context) error {
		var body []byte
		if method == http.MethodPost {
			b, err := io.ReadAll(io.LimitReader(c.Request().Body, 64*1024))
			if err != nil {
				return c.String(http.StatusBadRequest, "bad body")
			}
			body = b
		}
		status, data, err := requestData(method, path, body)
		if err != nil {
			return c.String(http.StatusBadGateway, "data server unavailable")
		}
		return c.Blob(status, "application/json", data)
	}
}

// RegisterDataProxy は /api/... に中継の口を作る（ブラウザから呼べるよう CORS も付ける）
func RegisterDataProxy(e *echo.Echo) {
	g := e.Group("/api", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Response().Header()
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			if c.Request().Method == http.MethodOptions {
				return c.NoContent(http.StatusNoContent)
			}
			return next(c)
		}
	})
	g.GET("/items", proxyTo(http.MethodGet, "/items"))
	g.POST("/items/combine", proxyTo(http.MethodPost, "/items/combine"))
	g.POST("/mech/merge", proxyTo(http.MethodPost, "/mech/merge"))
	g.OPTIONS("/*", func(c echo.Context) error { return nil })
	g.GET("/ping", func(c echo.Context) error { return c.String(http.StatusOK, "pong") })
}
