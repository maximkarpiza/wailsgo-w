package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type AIOAuth struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"`
	AccountID    string `json:"accountId,omitempty"`
	Email        string `json:"email,omitempty"`
	OrgID        string `json:"orgId,omitempty"`
	OrgName      string `json:"orgName,omitempty"`
	Server       string `json:"server,omitempty"`
}

type AIConfig struct {
	Provider        string   `json:"provider"`
	BaseURL         string   `json:"baseUrl"`
	APIKey          string   `json:"apiKey"`
	Model           string   `json:"model"`
	CustomPrompt    string   `json:"customPrompt,omitempty"`
	ReasoningEffort string   `json:"reasoningEffort,omitempty"`
	AnalyzeOnOpen   string   `json:"analyzeOnOpen,omitempty"`
	AuthMode        string   `json:"authMode,omitempty"`
	OAuth           *AIOAuth `json:"oauth,omitempty"`
}

type AIModel struct {
	ID      string `json:"id"`
	OwnedBy string `json:"ownedBy,omitempty"`
}

type AIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIChatRequest struct {
	SessionID string          `json:"sessionId"`
	Messages  []AIChatMessage `json:"messages"`
}

type AIChatStart struct {
	ID string `json:"id"`
}

type AIToolEvent struct {
	CallID  string `json:"callId"`
	Name    string `json:"name"`
	Summary string `json:"summary,omitempty"`
	State   string `json:"state"`
	Error   string `json:"error,omitempty"`
}

type AIEvent struct {
	ID    string       `json:"id"`
	Delta string       `json:"delta,omitempty"`
	Done  bool         `json:"done"`
	Error string       `json:"error,omitempty"`
	Tool  *AIToolEvent `json:"tool,omitempty"`
}

const (
	aiProviderOpenCodeGo = "opencode-go"
	aiProviderOpenAI     = "openai"
	aiProviderCustom     = "custom"

	aiAuthKey   = "key"
	aiAuthOAuth = "oauth"

	aiOAuthClientID   = "opencode-cli"
	aiDeviceGrantType = "urn:ietf:params:oauth:grant-type:device_code"
)

var (
	aiSaveMu        sync.Mutex
	aiConsoleServer = "https://opencode.ai/console"
)

type aiDeviceCode struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

type aiDeviceToken struct {
	AccessToken      string  `json:"access_token"`
	RefreshToken     string  `json:"refresh_token"`
	ExpiresIn        int     `json:"expires_in"`
	TokenType        string  `json:"token_type"`
	OrgID            *string `json:"org_id"`
	Error            string  `json:"error"`
	ErrorDescription string  `json:"error_description"`
}

type AILoginStart struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	UserCode  string `json:"userCode"`
	ExpiresIn int    `json:"expiresIn"`
}

type AILoginEvent struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Error   string `json:"error,omitempty"`
	Email   string `json:"email,omitempty"`
	OrgName string `json:"orgName,omitempty"`
}

func defaultAIBaseURL(provider string) string {
	switch provider {
	case aiProviderOpenCodeGo:
		return "https://opencode.ai/inference/go/v1"
	case aiProviderOpenAI:
		return "https://api.openai.com/v1"
	}
	return ""
}

func aiConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "WailsGoStudio", "ai.json")
}

func oldAIConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "WailsStudio", "ai.json")
}

func loadAIConfig() AIConfig {
	cfg := AIConfig{Provider: aiProviderOpenCodeGo}
	data, err := os.ReadFile(aiConfigPath())
	if err != nil {
		data, err = os.ReadFile(oldAIConfigPath())
	}
	if err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	if cfg.Provider == "" {
		cfg.Provider = aiProviderOpenCodeGo
	}
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = defaultAIBaseURL(cfg.Provider)
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.ReasoningEffort = strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort))
	if cfg.ReasoningEffort == "" {
		cfg.ReasoningEffort = defaultReasoningEffort(cfg.Provider)
	}
	cfg.AnalyzeOnOpen = normalizeAnalyzeOnOpen(cfg.AnalyzeOnOpen)
	cfg.AuthMode = strings.TrimSpace(cfg.AuthMode)
	if cfg.AuthMode == "" {
		if cfg.OAuth != nil && cfg.OAuth.AccessToken != "" {
			cfg.AuthMode = aiAuthOAuth
		} else {
			cfg.AuthMode = aiAuthKey
		}
	}
	return cfg
}

func normalizeAnalyzeOnOpen(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "always", "never", "ask":
		return strings.ToLower(strings.TrimSpace(v))
	}
	return "ask"
}

func defaultReasoningEffort(provider string) string {
	if provider == aiProviderOpenCodeGo {
		return "high"
	}
	return "auto"
}

// GetAIConfig returns saved AI provider settings.
func (s *StudioService) GetAIConfig() (AIConfig, error) {
	cfg := loadAIConfig()
	return cfg, nil
}

func saveAIConfigRaw(cfg AIConfig) (AIConfig, error) {
	path := aiConfigPath()
	aiSaveMu.Lock()
	defer aiSaveMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return cfg, err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return cfg, err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// SaveAIConfig saves AI provider settings to the user config directory.
func (s *StudioService) SaveAIConfig(cfg AIConfig) (AIConfig, error) {
	existing := loadAIConfig()
	cfg.Provider = strings.TrimSpace(cfg.Provider)
	if cfg.Provider == "" {
		cfg.Provider = aiProviderOpenCodeGo
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultAIBaseURL(cfg.Provider)
	}
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.CustomPrompt = strings.TrimSpace(cfg.CustomPrompt)
	cfg.ReasoningEffort = strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort))
	if cfg.ReasoningEffort == "" {
		cfg.ReasoningEffort = defaultReasoningEffort(cfg.Provider)
	}
	cfg.AnalyzeOnOpen = strings.ToLower(strings.TrimSpace(cfg.AnalyzeOnOpen))
	if cfg.AnalyzeOnOpen == "" {
		cfg.AnalyzeOnOpen = normalizeAnalyzeOnOpen(existing.AnalyzeOnOpen)
	} else {
		cfg.AnalyzeOnOpen = normalizeAnalyzeOnOpen(cfg.AnalyzeOnOpen)
	}
	cfg.AuthMode = strings.TrimSpace(cfg.AuthMode)
	if cfg.OAuth == nil {
		cfg.OAuth = existing.OAuth
	}
	if cfg.Provider != aiProviderOpenCodeGo {
		cfg.AuthMode = aiAuthKey
	} else {
		if cfg.AuthMode == "" {
			if cfg.OAuth != nil && cfg.OAuth.AccessToken != "" {
				cfg.AuthMode = aiAuthOAuth
			} else {
				cfg.AuthMode = aiAuthKey
			}
		}
		if cfg.AuthMode == aiAuthOAuth && (cfg.OAuth == nil || cfg.OAuth.AccessToken == "") {
			cfg.AuthMode = aiAuthKey
		}
		if cfg.AuthMode == aiAuthOAuth && cfg.APIKey == "" {
			cfg.APIKey = existing.APIKey
		}
	}
	return saveAIConfigRaw(cfg)
}

func aiConsoleEndpoint(path string) string {
	return strings.TrimRight(aiConsoleServer, "/") + path
}

func aiHTTPJSON(ctx context.Context, method, target string, payload any, headers map[string]string, out any) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "wails-studio/0.1")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if out != nil && len(data) > 0 {
		_ = json.Unmarshal(data, out)
	}
	return resp.StatusCode, data, nil
}

func aiFriendlyLoginError(code, desc string) string {
	switch code {
	case "access_denied":
		return "вход в OpenCode отклонён"
	case "expired_token":
		return "код входа истёк — начните вход заново"
	case "invalid_grant":
		return "сессия OpenCode истекла — войдите через браузер снова"
	}
	if desc != "" {
		return desc
	}
	if code != "" {
		return "ошибка входа OpenCode: " + code
	}
	return "не удалось завершить вход OpenCode"
}

// AILogout clears the saved OpenCode browser session.
func (s *StudioService) AILogout() (AIConfig, error) {
	cfg := loadAIConfig()
	cfg.OAuth = nil
	cfg.AuthMode = aiAuthKey
	return saveAIConfigRaw(cfg)
}

// AIStartBrowserLogin starts the OpenCode Console device-code sign-in and opens the browser.
func (s *StudioService) AIStartBrowserLogin() (*AILoginStart, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	var device aiDeviceCode
	status, data, err := aiHTTPJSON(ctx, http.MethodPost, aiConsoleEndpoint("/auth/device/code"), map[string]any{
		"client_id":          aiOAuthClientID,
		"supports_org_scope": true,
	}, nil, &device)
	if err != nil {
		return nil, fmt.Errorf("сетевая ошибка: %w", err)
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", status, aiErrorText(data))
	}
	if device.DeviceCode == "" {
		return nil, errors.New("сервер OpenCode не вернул device_code")
	}
	verifyURL := device.VerificationURIComplete
	if verifyURL == "" {
		verifyURL = device.VerificationURI
	}
	if verifyURL != "" {
		base, berr := url.Parse(strings.TrimRight(aiConsoleServer, "/") + "/")
		ref, rerr := url.Parse(verifyURL)
		if berr == nil && rerr == nil {
			verifyURL = base.ResolveReference(ref).String()
		}
	}
	if verifyURL == "" {
		return nil, errors.New("сервер OpenCode не вернул ссылку для входа")
	}
	interval := device.Interval
	if interval <= 0 {
		interval = 5
	}
	expiresIn := device.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 600
	}
	loginCtx, loginCancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.aiLoginSeq++
	id := fmt.Sprintf("login-%d", s.aiLoginSeq)
	if s.aiLogins == nil {
		s.aiLogins = map[string]context.CancelFunc{}
	}
	s.aiLogins[id] = loginCancel
	s.mu.Unlock()
	go s.runBrowserLogin(loginCtx, id, device.DeviceCode, interval, expiresIn)
	_ = s.OpenPreviewURL(verifyURL)
	return &AILoginStart{ID: id, URL: verifyURL, UserCode: device.UserCode, ExpiresIn: expiresIn}, nil
}

// AICancelBrowserLogin stops an in-progress browser sign-in.
func (s *StudioService) AICancelBrowserLogin(id string) error {
	s.mu.Lock()
	cancel := s.aiLogins[id]
	if cancel != nil {
		delete(s.aiLogins, id)
	}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}

func (s *StudioService) emitAILogin(ev AILoginEvent) {
	if s.app != nil {
		s.app.Event.Emit("studio:ai-login", ev)
	}
}

func (s *StudioService) clearAILogin(id string) {
	s.mu.Lock()
	if cancel, ok := s.aiLogins[id]; ok {
		cancel()
		delete(s.aiLogins, id)
	}
	s.mu.Unlock()
}

func (s *StudioService) runBrowserLogin(ctx context.Context, id, deviceCode string, interval, expiresIn int) {
	defer s.clearAILogin(id)
	deadline := time.Now().Add(time.Duration(expiresIn) * time.Second)
	wait := time.Duration(interval) * time.Second
	if wait < time.Second {
		wait = 5 * time.Second
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if time.Now().After(deadline) {
			s.emitAILogin(AILoginEvent{ID: id, State: "error", Error: "время ожидания входа истекло — начните вход заново"})
			return
		}
		reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		_, data, err := aiHTTPJSON(reqCtx, http.MethodPost, aiConsoleEndpoint("/auth/device/token"), map[string]any{
			"grant_type":  aiDeviceGrantType,
			"device_code": deviceCode,
			"client_id":   aiOAuthClientID,
		}, nil, nil)
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		var tok aiDeviceToken
		if err := json.Unmarshal(data, &tok); err != nil {
			continue
		}
		if tok.AccessToken != "" {
			oauth, err := aiBuildOAuth(ctx, tok)
			if err != nil {
				s.emitAILogin(AILoginEvent{ID: id, State: "error", Error: err.Error()})
				return
			}
			cfg := loadAIConfig()
			if cfg.Provider != aiProviderOpenCodeGo {
				cfg.BaseURL = defaultAIBaseURL(aiProviderOpenCodeGo)
			}
			cfg.Provider = aiProviderOpenCodeGo
			if strings.TrimSpace(cfg.BaseURL) == "" {
				cfg.BaseURL = defaultAIBaseURL(aiProviderOpenCodeGo)
			}
			cfg.AuthMode = aiAuthOAuth
			cfg.OAuth = oauth
			if _, err := saveAIConfigRaw(cfg); err != nil {
				s.emitAILogin(AILoginEvent{ID: id, State: "error", Error: "не удалось сохранить вход: " + err.Error()})
				return
			}
			s.emitAILogin(AILoginEvent{ID: id, State: "success", Email: oauth.Email, OrgName: oauth.OrgName})
			return
		}
		switch tok.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			wait += 5 * time.Second
			continue
		default:
			s.emitAILogin(AILoginEvent{ID: id, State: "error", Error: aiFriendlyLoginError(tok.Error, tok.ErrorDescription)})
			return
		}
	}
}

func aiBuildOAuth(ctx context.Context, tok aiDeviceToken) (*AIOAuth, error) {
	expiresIn := tok.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	oauth := &AIOAuth{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(expiresIn) * time.Second).UnixMilli(),
		Server:       aiConsoleServer,
	}
	headers := map[string]string{"Authorization": "Bearer " + tok.AccessToken}
	mctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var user struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if status, _, err := aiHTTPJSON(mctx, http.MethodGet, aiConsoleEndpoint("/api/user"), nil, headers, &user); err == nil && status >= 200 && status < 300 {
		oauth.AccountID = user.ID
		oauth.Email = user.Email
	}
	var orgs []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if status, _, err := aiHTTPJSON(mctx, http.MethodGet, aiConsoleEndpoint("/api/orgs"), nil, headers, &orgs); err == nil && status >= 200 && status < 300 {
		sort.Slice(orgs, func(i, j int) bool {
			if orgs[i].Name != orgs[j].Name {
				return orgs[i].Name < orgs[j].Name
			}
			return orgs[i].ID < orgs[j].ID
		})
		if tok.OrgID != nil && *tok.OrgID != "" {
			found := false
			for _, o := range orgs {
				if o.ID == *tok.OrgID {
					oauth.OrgID = o.ID
					oauth.OrgName = o.Name
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("организация OpenCode не найдена: %s", *tok.OrgID)
			}
		} else if len(orgs) > 0 {
			oauth.OrgID = orgs[0].ID
			oauth.OrgName = orgs[0].Name
		}
	} else if tok.OrgID != nil && *tok.OrgID != "" {
		oauth.OrgID = *tok.OrgID
	}
	return oauth, nil
}

func aiRefreshOAuth(cfg *AIConfig) error {
	if cfg.OAuth == nil || cfg.OAuth.RefreshToken == "" {
		return errors.New("сессия OpenCode истекла — войдите через браузер снова")
	}
	server := strings.TrimRight(cfg.OAuth.Server, "/")
	if server == "" {
		server = aiConsoleServer
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var tok aiDeviceToken
	status, data, err := aiHTTPJSON(ctx, http.MethodPost, server+"/auth/device/token", map[string]any{
		"grant_type":    "refresh_token",
		"refresh_token": cfg.OAuth.RefreshToken,
		"client_id":     aiOAuthClientID,
	}, nil, &tok)
	if err != nil {
		return fmt.Errorf("не удалось обновить сессию OpenCode: %w", err)
	}
	if status < 200 || status >= 300 || tok.AccessToken == "" {
		if tok.Error == "invalid_grant" {
			return errors.New("сессия OpenCode истекла — войдите через браузер снова")
		}
		if tok.Error != "" {
			return fmt.Errorf("не удалось обновить сессию OpenCode: %s", aiFriendlyLoginError(tok.Error, tok.ErrorDescription))
		}
		return fmt.Errorf("не удалось обновить сессию OpenCode (HTTP %d): %s", status, aiErrorText(data))
	}
	cfg.OAuth.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		cfg.OAuth.RefreshToken = tok.RefreshToken
	}
	expiresIn := tok.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	cfg.OAuth.ExpiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second).UnixMilli()
	if tok.OrgID != nil && *tok.OrgID != "" {
		cfg.OAuth.OrgID = *tok.OrgID
	}
	return nil
}

func aiResolveAuth(cfg *AIConfig) (string, string, error) {
	if cfg.Provider == aiProviderOpenCodeGo && cfg.AuthMode == aiAuthOAuth && cfg.OAuth != nil {
		if cfg.OAuth.AccessToken == "" {
			return "", "", errors.New("войдите в OpenCode через браузер")
		}
		if time.Now().UnixMilli() >= cfg.OAuth.ExpiresAt-60_000 {
			if err := aiRefreshOAuth(cfg); err != nil {
				return "", "", err
			}
			saved := loadAIConfig()
			saved.OAuth = cfg.OAuth
			saved.AuthMode = aiAuthOAuth
			_, _ = saveAIConfigRaw(saved)
		}
		return cfg.OAuth.AccessToken, cfg.OAuth.OrgID, nil
	}
	if cfg.APIKey == "" {
		return "", "", errors.New("не указан API-ключ")
	}
	return cfg.APIKey, "", nil
}

func aiRequestHeaders(req *http.Request, cfg AIConfig, token, orgID, sessionID string) {
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "wails-studio/0.1")
	if orgID != "" {
		req.Header.Set("x-org-id", orgID)
	}
	if cfg.Provider == aiProviderOpenCodeGo {
		if sessionID == "" {
			sessionID = "wails-studio"
		}
		req.Header.Set("x-opencode-session", sessionID)
		req.Header.Set("x-opencode-session-id", sessionID)
		req.Header.Set("x-session-affinity", sessionID)
		req.Header.Set("X-Session-Id", sessionID)
		req.Header.Set("x-opencode-client", "wails-studio")
	}
}

// AIModels loads the list of models from the OpenAI-compatible /models endpoint.
func (s *StudioService) AIModels(provider, baseURL, apiKey string) ([]AIModel, error) {
	cfg := AIConfig{Provider: strings.TrimSpace(provider), BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), APIKey: strings.TrimSpace(apiKey)}
	if cfg.Provider == "" {
		cfg.Provider = aiProviderOpenCodeGo
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultAIBaseURL(cfg.Provider)
	}
	if cfg.APIKey == "" {
		// allow using the saved key or OAuth session if the form left the key empty
		saved := loadAIConfig()
		if saved.Provider == cfg.Provider && (baseURL == "" || cfg.BaseURL == saved.BaseURL) {
			cfg.APIKey = saved.APIKey
			cfg.AuthMode = saved.AuthMode
			cfg.OAuth = saved.OAuth
		}
	} else {
		cfg.AuthMode = aiAuthKey
	}
	token, orgID, err := aiResolveAuth(&cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.BaseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	aiRequestHeaders(req, cfg, token, orgID, "")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("сетевая ошибка: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, aiErrorText(body))
	}
	var parsed struct {
		Data []struct {
			ID      string `json:"id"`
			OwnedBy string `json:"owned_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("некорректный ответ /models: %w", err)
	}
	out := make([]AIModel, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		if strings.TrimSpace(m.ID) != "" {
			out = append(out, AIModel{ID: m.ID, OwnedBy: m.OwnedBy})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func aiErrorText(body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Error.Message != "" {
			if parsed.Error.Type != "" {
				return parsed.Error.Type + ": " + parsed.Error.Message
			}
			return parsed.Error.Message
		}
		if parsed.Message != "" {
			return parsed.Message
		}
	}
	s := strings.TrimSpace(string(body))
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

// AIChat starts a streaming chat completion and emits "studio:ai" events.
func (s *StudioService) AIChat(req AIChatRequest) (*AIChatStart, error) {
	cfg := loadAIConfig()
	token, orgID, err := aiResolveAuth(&cfg)
	if err != nil {
		if cfg.Provider == aiProviderOpenCodeGo && cfg.AuthMode == aiAuthOAuth {
			return nil, fmt.Errorf("не настроен ИИ: %w", err)
		}
		return nil, errors.New("не настроен ИИ: войдите в OpenCode через браузер или укажите API-ключ в настройках ассистента")
	}
	if cfg.Model == "" {
		return nil, errors.New("не выбрана модель ИИ")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("не указан Base URL ИИ")
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("пустой запрос")
	}
	s.mu.Lock()
	s.aiSeq++
	id := fmt.Sprintf("ai-%d", s.aiSeq)
	ctx, cancel := context.WithCancel(context.Background())
	if s.aiCancels == nil {
		s.aiCancels = map[string]context.CancelFunc{}
	}
	s.aiCancels[id] = cancel
	s.mu.Unlock()

	go s.runAIChat(ctx, id, cfg, token, orgID, req)
	return &AIChatStart{ID: id}, nil
}

// AIStop cancels an in-flight AI request.
func (s *StudioService) AIStop(id string) error {
	s.mu.Lock()
	cancel := s.aiCancels[id]
	if cancel != nil {
		delete(s.aiCancels, id)
	}
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}

func (s *StudioService) emitAI(ev AIEvent) {
	if s.app != nil {
		s.app.Event.Emit("studio:ai", ev)
	}
}

func (s *StudioService) finishAI(id string, err error) {
	s.mu.Lock()
	if cancel, ok := s.aiCancels[id]; ok {
		cancel()
		delete(s.aiCancels, id)
	}
	s.mu.Unlock()
	ev := AIEvent{ID: id, Done: true}
	if err != nil {
		ev.Error = err.Error()
	}
	s.emitAI(ev)
}

type aiToolCall struct {
	ID   string
	Name string
	Args string
}

func aiMentionsTools(body []byte) bool {
	s := strings.ToLower(string(body))
	return strings.Contains(s, "tool") || strings.Contains(s, "function")
}

func aiMentionsReasoning(body []byte) bool {
	s := strings.ToLower(string(body))
	return strings.Contains(s, "reasoning") || strings.Contains(s, "thinking")
}

func (s *StudioService) runAIChat(ctx context.Context, id string, cfg AIConfig, token, orgID string, req AIChatRequest) {
	messages := make([]map[string]any, 0, len(req.Messages)+8)
	for _, m := range req.Messages {
		messages = append(messages, map[string]any{"role": m.Role, "content": m.Content})
	}
	useTools := true
	useReasoning := cfg.ReasoningEffort != "" && cfg.ReasoningEffort != "auto"
	for round := 0; ; round++ {
		effort := ""
		if useReasoning {
			effort = cfg.ReasoningEffort
		}
		text, calls, err, toolsUnsupported, reasoningUnsupported := s.aiStreamRound(ctx, id, cfg, token, orgID, req.SessionID, messages, useTools, effort)
		if err != nil {
			if ctx.Err() != nil {
				s.finishAI(id, nil)
				return
			}
			s.finishAI(id, err)
			return
		}
		if reasoningUnsupported && useReasoning {
			useReasoning = false
			round--
			continue
		}
		if toolsUnsupported && useTools {
			useTools = false
			round--
			continue
		}
		if len(calls) == 0 {
			s.finishAI(id, nil)
			return
		}
		tcList := make([]map[string]any, 0, len(calls))
		for _, c := range calls {
			tcList = append(tcList, map[string]any{
				"id":   c.ID,
				"type": "function",
				"function": map[string]any{
					"name":      c.Name,
					"arguments": c.Args,
				},
			})
		}
		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    text,
			"tool_calls": tcList,
		})
		for _, c := range calls {
			if ctx.Err() != nil {
				s.finishAI(id, nil)
				return
			}
			summary := aiToolSummary(c.Name, c.Args)
			s.emitAI(AIEvent{ID: id, Tool: &AIToolEvent{CallID: c.ID, Name: c.Name, Summary: summary, State: "running"}})
			result, execErr := s.aiRunTool(ctx, c.Name, c.Args)
			if execErr != nil {
				result = "Ошибка: " + execErr.Error()
				s.emitAI(AIEvent{ID: id, Tool: &AIToolEvent{CallID: c.ID, Name: c.Name, Summary: summary, State: "error", Error: execErr.Error()}})
			} else {
				s.emitAI(AIEvent{ID: id, Tool: &AIToolEvent{CallID: c.ID, Name: c.Name, Summary: summary, State: "done"}})
			}
			if len(result) > 200000 {
				result = result[:200000] + "\n…(результат обрезан)"
			}
			messages = append(messages, map[string]any{
				"role":         "tool",
				"tool_call_id": c.ID,
				"content":      result,
			})
		}
	}
}

// aiStreamRound performs one streaming chat completion round with the default
// tool definitions.
func (s *StudioService) aiStreamRound(ctx context.Context, id string, cfg AIConfig, token, orgID, sessionID string, messages []map[string]any, withTools bool, reasoningEffort string) (string, []aiToolCall, error, bool, bool) {
	return s.aiStreamRoundWithTools(ctx, id, cfg, token, orgID, sessionID, messages, withTools, aiToolDefinitions(), reasoningEffort)
}

// aiStreamRoundWithTools performs one streaming chat completion round and returns the
// assistant text plus any tool calls requested by the model.
func (s *StudioService) aiStreamRoundWithTools(ctx context.Context, id string, cfg AIConfig, token, orgID, sessionID string, messages []map[string]any, withTools bool, tools []map[string]any, reasoningEffort string) (string, []aiToolCall, error, bool, bool) {
	payload := map[string]any{
		"model":    cfg.Model,
		"messages": messages,
		"stream":   true,
	}
	if withTools {
		payload["tools"] = tools
		payload["tool_choice"] = "auto"
	}
	if reasoningEffort != "" {
		payload["reasoning_effort"] = reasoningEffort
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", nil, err, false, false
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return "", nil, err, false, false
	}
	aiRequestHeaders(httpReq, cfg, token, orgID, sessionID)
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", nil, fmt.Errorf("сетевая ошибка: %w", err), false, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if reasoningEffort != "" && resp.StatusCode == 400 && aiMentionsReasoning(body) {
			return "", nil, nil, false, true
		}
		if withTools && resp.StatusCode == 400 && aiMentionsTools(body) {
			return "", nil, nil, true, false
		}
		return "", nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, aiErrorText(body)), false, false
	}
	type rawToolCall struct {
		Index    int    `json:"index"`
		ID       string `json:"id"`
		Function struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		} `json:"function"`
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") && !strings.Contains(ct, "event-stream") {
		// Non-streaming JSON response.
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		var parsed struct {
			Choices []struct {
				Message struct {
					Content   string        `json:"content"`
					ToolCalls []rawToolCall `json:"tool_calls"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Choices) == 0 {
			return "", nil, fmt.Errorf("некорректный ответ ИИ: %s", aiErrorText(body)), false, false
		}
		msg := parsed.Choices[0].Message
		if msg.Content != "" {
			s.emitAI(AIEvent{ID: id, Delta: msg.Content})
		}
		var calls []aiToolCall
		for i, tc := range msg.ToolCalls {
			if tc.Function.Name == "" {
				continue
			}
			callID := tc.ID
			if callID == "" {
				callID = fmt.Sprintf("call_%d", i)
			}
			calls = append(calls, aiToolCall{ID: callID, Name: tc.Function.Name, Args: tc.Function.Arguments})
		}
		return msg.Content, calls, nil, false, false
	}
	type acc struct {
		id   string
		name string
		args string
	}
	accs := map[int]*acc{}
	var order []int
	var text strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content   string        `json:"content"`
					ToolCalls []rawToolCall `json:"tool_calls"`
				} `json:"delta"`
				Message struct {
					Content   string        `json:"content"`
					ToolCalls []rawToolCall `json:"tool_calls"`
				} `json:"message"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return "", nil, errors.New(chunk.Error.Message), false, false
		}
		for _, ch := range chunk.Choices {
			delta := ch.Delta.Content
			if delta == "" {
				delta = ch.Message.Content
			}
			if delta != "" {
				text.WriteString(delta)
				s.emitAI(AIEvent{ID: id, Delta: delta})
			}
			tcs := ch.Delta.ToolCalls
			if len(tcs) == 0 {
				tcs = ch.Message.ToolCalls
			}
			for _, tc := range tcs {
				a := accs[tc.Index]
				if a == nil {
					a = &acc{}
					accs[tc.Index] = a
					order = append(order, tc.Index)
				}
				if tc.ID != "" {
					a.id = tc.ID
				}
				if tc.Function.Name != "" {
					a.name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					a.args += tc.Function.Arguments
				}
			}
		}
	}
	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		return "", nil, err, false, false
	}
	sort.Ints(order)
	var calls []aiToolCall
	for _, idx := range order {
		a := accs[idx]
		if a.name == "" {
			continue
		}
		callID := a.id
		if callID == "" {
			callID = fmt.Sprintf("call_%d", idx)
		}
		calls = append(calls, aiToolCall{ID: callID, Name: a.name, Args: a.args})
	}
	return text.String(), calls, nil, false, false
}
