package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/futugyou/openclaw/core"
	"github.com/google/uuid"
)

type SessionWebhookState struct {
	WebhookUrl   string
	ExpiresAtUtc time.Time
}

type DingTalkSendRequest struct {
	MsgType            string           `json:"msgType"`
	MsgParam           DingTalkMsgParam `json:"msgParam"`
	ReceiverUserIdList []string         `json:"receiverUserIdList"`
}

type DingTalkMsgParam struct {
	Text     string `json:"text"`
	ImageId  string `json:"imageId"`
	FileId   string `json:"fileId"`
	FileName string `json:"fileName"`
}

type DingTalkTokenRequest struct {
	AppKey    string `json:"appKey"`
	AppSecret string `json:"appSecret"`
}

type DingTalkGatewayConnectionRequest struct {
	ClientId      string                 `json:"clientId"`
	ClientSecret  string                 `json:"clientSecret"`
	Ua            string                 `json:"ua"`
	Subscriptions []DingTalkSubscription `json:"subscriptions"`
}

type DingTalkSubscription struct {
	Type  string `json:"type"`
	Topic string `json:"topic"`
}

type DingTalkGatewayConnectionResponse struct {
	Endpoint string `json:"endpoint"`
	Ticket   string `json:"ticket"`
}

type DingTalkStreamResponse struct {
	Code    int                           `json:"code"`
	Message string                        `json:"message"`
	Headers DingTalkStreamResponseHeaders `json:"headers"`
	Data    string                        `json:"data"`
}

type DingTalkStreamResponseHeaders struct {
	MessageId   string `json:"messageId"`
	ContentType string `json:"contentType"`
}

type DingTalkSessionWebhookMessage struct {
	MsgType string                     `json:"msgtype"`
	Text    DingTalkSessionWebhookText `json:"text"`
}

type DingTalkSessionWebhookText struct {
	Content string `json:"content"`
}

func NewDingTalkSendRequest(msgParam DingTalkMsgParam, receiverUserIdList []string) DingTalkSendRequest {
	if receiverUserIdList == nil {
		receiverUserIdList = []string{}
	}
	return DingTalkSendRequest{
		MsgType:            "text",
		MsgParam:           msgParam,
		ReceiverUserIdList: receiverUserIdList,
	}
}

func NewDingTalkSessionWebhookMessage(content string) DingTalkSessionWebhookMessage {
	return DingTalkSessionWebhookMessage{
		MsgType: "text",
		Text: DingTalkSessionWebhookText{
			Content: content,
		},
	}
}

var _ core.IChannelAdapter = (*DingTalkChannel)(nil)
var _ core.IRestartableChannelAdapter = (*DingTalkChannel)(nil)

const DingTalkBase = "https://api.dingtalk.com"
const DingTalkStreamEndpoint = "https://api.dingtalk.com/v1.0/robot/robotCode/%s/webhook/stream"
const DedupTtlMs int64 = 5 * 60 * 1_000 // 5 min TTL
const DedupMaxSize int = 2_000          // max 2000 entries

type DingTalkChannel struct {
	initialConfig   core.DingTalkChannelConfig
	httpclient      *http.Client
	logger          *slog.Logger
	runtimeOverride *core.DingTalkChannelConfig

	lifecycleMu sync.Mutex
	cancelFunc  context.CancelFunc
	done        chan struct{}

	stateMu         sync.RWMutex
	sessionWebhooks map[string]SessionWebhookState
	appKey          string
	appSecret       string
	appId           string
	accessToken     string
	tokenExpiry     time.Time
	botUserId       string
	dedup           map[string]int64

	onMessageHandler core.ChannelMessageHandler
}

func NewDingTalkChannel(initialConfig core.DingTalkChannelConfig, logger *slog.Logger, httpclient *http.Client) *DingTalkChannel {
	if logger == nil {
		logger = slog.Default()
	}
	if httpclient == nil {
		httpclient = &http.Client{}
	}

	return &DingTalkChannel{initialConfig: initialConfig, logger: logger, httpclient: httpclient}
}

func (d *DingTalkChannel) Restart(pctx context.Context) error {
	d.lifecycleMu.Lock()
	defer d.lifecycleMu.Unlock()

	cancel, done := d.detachLoopLocked()
	d.stopAndWait(context.Background(), cancel, done)

	d.resetRuntimeState()
	return d.startLocked(pctx)
}

func (d *DingTalkChannel) ChannelId() string {
	return "dingtalk"
}

func (d *DingTalkChannel) Close(ctx context.Context) error {
	d.lifecycleMu.Lock()
	cancel, done := d.detachLoopLocked()
	d.lifecycleMu.Unlock()

	d.stopAndWait(ctx, cancel, done)
	return nil
}

func (d *DingTalkChannel) detachLoopLocked() (context.CancelFunc, chan struct{}) {
	cancel := d.cancelFunc
	done := d.done
	d.cancelFunc = nil
	d.done = nil
	return cancel, done
}

func (d *DingTalkChannel) stopAndWait(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-ctx.Done():
		}
	}
}
func (d *DingTalkChannel) resetRuntimeState() {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()

	d.accessToken = ""
	d.tokenExpiry = time.Time{}
	d.botUserId = ""
	d.sessionWebhooks = make(map[string]SessionWebhookState)
	d.dedup = make(map[string]int64)
}

func (d *DingTalkChannel) startLocked(pctx context.Context) error {
	cfg := d.GetEffectiveConfig()
	if !cfg.Enabled {
		d.logger.Info("DingTalk channel is disabled; set Enabled=true via admin API to activate.")
		return nil
	}

	d.stateMu.Lock()
	d.resolveCredentials(cfg)
	ok := d.validateCredentials()
	d.stateMu.Unlock()
	if !ok {
		return nil
	}

	ctx, cancel := context.WithCancel(pctx)
	done := make(chan struct{})
	d.cancelFunc = cancel
	d.done = done

	go d.runStreamLoop(ctx, done)
	return nil
}

func (d *DingTalkChannel) GetMessageReceivedHandler() core.ChannelMessageHandler {
	return d.onMessageHandler
}

func (d *DingTalkChannel) tryGetSessionWebhook(recipientId string) (string, bool) {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()

	state, ok := d.sessionWebhooks[recipientId]
	if !ok {
		return "", false
	}

	if time.Now().After(state.ExpiresAtUtc) {
		delete(d.sessionWebhooks, recipientId)
		return "", false
	}

	return state.WebhookUrl, state.WebhookUrl != ""
}

func (d *DingTalkChannel) Send(ctx context.Context, message *core.OutboundMessage) error {
	if message.Text == "" {
		return errors.New("DingTalk message is empty.")
	}

	markers, remaining := core.MediaMarkerExtract(message.Text)
	if remaining != "" {
		webhook, ok := d.tryGetSessionWebhook(message.RecipientId)
		if ok {
			content, _ := json.Marshal(DingTalkSessionWebhookMessage{
				MsgType: "text",
				Text:    DingTalkSessionWebhookText{Content: remaining},
			})

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewBuffer(content))
			if err != nil {
				return err
			}

			resp, err := d.httpclient.Do(req)
			if err != nil {
				return err
			}

			defer resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf("Error: Failed to update event (HTTP %d)", resp.StatusCode)
			}

			return nil
		} else {
			if err := d.refreshAccessToken(ctx); err != nil {
				return err
			}
			return d.sendTextMessage(ctx, message.RecipientId, remaining)
		}
	}

	for _, marker := range markers {
		if err := d.refreshAccessToken(ctx); err != nil {
			return err
		}
		if err := d.sendMarker(ctx, message.RecipientId, marker); err != nil {
			return err
		}
	}

	return nil
}

func (d *DingTalkChannel) uploadMedia(ctx context.Context, data []byte, mediaType string) (string, error) {
	endpoint := "/v1.0/im/files"
	formKey := "file"
	ext := ".bin"
	if mediaType == "image" {
		endpoint = "/v1.0/im/images"
		formKey = "image"
		ext = ".jpg"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	filename := uuid.New().String() + ext
	part, err := writer.CreateFormFile(formKey, filename)
	if err != nil {
		return "", fmt.Errorf("create multipart form file: %w", err)
	}

	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("write media data to form: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close multipart writer: %w", err)
	}

	url := DingTalkBase + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return "", fmt.Errorf("build http request: %w", err)
	}

	d.stateMu.RLock()
	token := d.accessToken
	d.stateMu.RUnlock()

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := d.httpclient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send media upload request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected http status %d: %s", resp.StatusCode, string(errBody))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	type uploadMediaResponse struct {
		MediaID string `json:"mediaId"`
	}

	var parsed uploadMediaResponse
	if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
		return "", fmt.Errorf("parse upload response json: %w", err)
	}

	d.logger.Warn("DingTalk media upload failed", "body", string(bodyBytes))
	return parsed.MediaID, nil
}

func (d *DingTalkChannel) sendMarker(ctx context.Context, recipientId string, marker core.MediaMarker) error {
	switch marker.Kind {
	case core.MediaMarkerImagePath, core.MediaMarkerImageUrl:
		data, err := d.fetchMediaBytes(ctx, marker)
		if err != nil {
			return err
		}
		mediaId, err := d.uploadMedia(ctx, data, "image")
		if err != nil {
			return err
		}
		if mediaId == "" {
			return errors.New("Media upload was rejected.")
		}
		body := DingTalkSendRequest{
			MsgType:            "image",
			MsgParam:           DingTalkMsgParam{ImageId: mediaId},
			ReceiverUserIdList: []string{recipientId},
		}
		return d.sendDingTalkMessage(ctx, recipientId, body)
	case core.MediaMarkerFilePath, core.MediaMarkerFileUrl:
		data, err := d.fetchMediaBytes(ctx, marker)
		if err != nil {
			return err
		}
		mediaId, err := d.uploadMedia(ctx, data, "image")
		if err != nil {
			return err
		}
		if mediaId == "" {
			return errors.New("Media upload was rejected.")
		}
		name := filepath.Base(marker.Value)
		if name == "" {
			name = "file"
		}
		body := DingTalkSendRequest{
			MsgType:            "file",
			MsgParam:           DingTalkMsgParam{FileId: mediaId, FileName: name},
			ReceiverUserIdList: []string{recipientId},
		}
		return d.sendDingTalkMessage(ctx, recipientId, body)
	case core.MediaMarkerAudioUrl, core.MediaMarkerVideoUrl:
		return nil
	default:
		return errors.New("Unsupported DingTalk media type.")
	}
}

func (d *DingTalkChannel) fetchMediaBytes(_ context.Context, marker core.MediaMarker) ([]byte, error) {
	if marker.Kind == core.MediaMarkerImagePath || marker.Kind == core.MediaMarkerFilePath {
		return os.ReadFile(marker.Value)
	}

	req, err := http.NewRequest(http.MethodGet, marker.Value, nil)
	if err != nil {
		return nil, err
	}

	resp, err := d.httpclient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (d *DingTalkChannel) sendTextMessage(ctx context.Context, recipientId string, text string) error {
	maxBytes := 8000
	if len([]byte(text)) > maxBytes {
		return errors.New("DingTalk message exceeds the provider text limit.")
	}

	body := DingTalkSendRequest{
		MsgType:            "text",
		MsgParam:           DingTalkMsgParam{Text: text},
		ReceiverUserIdList: []string{recipientId},
	}

	return d.sendDingTalkMessage(ctx, recipientId, body)
}

func (d *DingTalkChannel) sendDingTalkMessage(ctx context.Context, recipientId string, body DingTalkSendRequest) error {
	content, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/v1.0/im/messages?receiverUserId=%s", DingTalkBase, url.QueryEscape(recipientId))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(content))
	if err != nil {
		return err
	}

	d.stateMu.RLock()
	token := d.accessToken
	d.stateMu.RUnlock()

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := d.httpclient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Error: Failed to create event (HTTP %d)", resp.StatusCode)
	}

	var doc map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}

	for _, code := range []string{"code", "errcode"} {
		if value, ok := doc[code]; ok {
			if v, ok := value.(string); ok && v != "0" {
				return errors.New("DingTalk rejected the send.")
			}
			if v, ok := value.(int64); ok && v != 0 {
				return errors.New("DingTalk rejected the send.")
			}
		}
	}

	return nil
}

func (d *DingTalkChannel) refreshAccessToken(ctx context.Context) error {
	d.stateMu.RLock()
	accessToken := d.accessToken
	tokenExpiry := d.tokenExpiry
	d.stateMu.RUnlock()

	if accessToken != "" && time.Now().Before(tokenExpiry.Add(-10*time.Minute)) {
		return nil
	}

	content, _ := json.Marshal(DingTalkTokenRequest{
		AppKey:    d.appKey,
		AppSecret: d.appSecret,
	})

	var url = fmt.Sprintf("%s/v1.0/oauth2/accessToken", DingTalkBase)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(content))
	if err != nil {
		return err
	}

	resp, err := d.httpclient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Error: Failed to update event (HTTP %d)", resp.StatusCode)
	}

	var doc map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}

	accessToken, ok := doc["accessToken"].(string)
	if !ok || accessToken == "" {
		return errors.New("DingTalk token refresh failed")
	}

	exp, ok := doc["expireIn"].(int64)
	if !ok || exp <= 0 {
		exp = 7200
	}

	d.stateMu.Lock()
	d.accessToken = accessToken
	d.tokenExpiry = time.Now().Add(time.Duration(exp) * time.Second)
	d.stateMu.Unlock()

	d.logger.Info(fmt.Sprintf("DingTalk Access Token refreshed (expires in %ds).", exp))
	return nil
}

func (d *DingTalkChannel) SetMessageReceivedHandler(handler core.ChannelMessageHandler) {
	d.onMessageHandler = handler
}

func (d *DingTalkChannel) Start(pctx context.Context) error {
	cfg := d.GetEffectiveConfig()
	if !cfg.Enabled {
		d.logger.Info("DingTalk channel is disabled; set Enabled=true via admin API to activate.")
		return nil
	}

	d.resolveCredentials(cfg)
	if !d.validateCredentials() {
		return nil
	}

	ctx, cancel := context.WithCancel(pctx)
	done := make(chan struct{})

	d.stateMu.Lock()
	d.cancelFunc = cancel
	d.done = done
	d.stateMu.Unlock()

	go d.runStreamLoop(ctx, done)
	return nil
}

func (d *DingTalkChannel) openStreamConnection(ctx context.Context) (*DingTalkGatewayConnectionResponse, error) {
	requestBody := DingTalkGatewayConnectionRequest{
		ClientId:     d.appKey,
		ClientSecret: d.appSecret,
		Ua:           "openclaw-dotnet/1.0",
		Subscriptions: []DingTalkSubscription{
			{Type: "EVENT", Topic: "*"},
			{Type: "CALLBACK", Topic: "/v1.0/im/bot/messages/get"},
		},
	}

	utl := fmt.Sprintf("%s/v1.0/gateway/connections/open", DingTalkBase)

	data, _ := json.Marshal(requestBody)
	req, err := http.NewRequestWithContext(ctx, "POST", utl, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	resp, err := d.httpclient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("DingTalk stream connection open failed: %d", resp.StatusCode)
	}

	var opened DingTalkGatewayConnectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&opened); err != nil {
		return nil, err
	}

	if opened.Endpoint == "" || opened.Ticket == "" {
		return nil, fmt.Errorf("dingTalk stream connection open returned invalid payload")
	}

	return &opened, nil
}

func (d *DingTalkChannel) runStreamLoop(ctx context.Context, done chan struct{}) {
	defer close(done)

	backoff := 2 * time.Second
	const maxBackoff = 60 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}

		err := d.runOnce(ctx)
		if ctx.Err() != nil || errors.Is(err, context.Canceled) {
			return
		}

		d.logger.Warn("DingTalk stream error; reconnecting",
			"backoff_sec", backoff.Seconds(),
			"err", err,
		)

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func (d *DingTalkChannel) runOnce(ctx context.Context) error {
	connInfo, err := d.openStreamConnection(ctx)
	if err != nil {
		return fmt.Errorf("open stream connection: %w", err)
	}

	wsURL, err := buildStreamURL(connInfo.Endpoint, connInfo.Ticket)
	if err != nil {
		return err
	}

	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	ws, _, err := websocket.Dial(dialCtx, wsURL, nil)
	cancel()
	if err != nil {
		return fmt.Errorf("dial websocket: %w", err)
	}
	defer func() {
		_ = ws.Close(websocket.StatusNormalClosure, "closing")
	}()

	// 限制单条消息最大读取大小（例如 4MB）
	ws.SetReadLimit(4 << 20)

	// 定时保活 ping
	keepAliveCtx, stopKeepAlive := context.WithCancel(ctx)
	defer stopKeepAlive()
	go d.keepAliveLoop(keepAliveCtx, ws, 30*time.Second)

	d.logger.Info("DingTalk WebSocket connected")
	return d.processStreamMessages(ctx, ws)
}

func (d *DingTalkChannel) SetRuntimeConfig(cfg core.DingTalkChannelConfig) {
	d.runtimeOverride = &cfg
}

func (d *DingTalkChannel) GetEffectiveConfig() core.DingTalkChannelConfig {
	if d.runtimeOverride != nil {
		return *d.runtimeOverride
	}
	return d.initialConfig
}

func (d *DingTalkChannel) UpdateConfig(ctx context.Context, newConfig core.DingTalkChannelConfig) error {
	d.SetRuntimeConfig(newConfig)
	d.logger.Info("DingTalk runtime config updated via API — reconnecting.")
	return d.Restart(ctx)
}

func (d *DingTalkChannel) resolveCredentials(cfg core.DingTalkChannelConfig) {
	d.appId = core.SecretResolverInstance.Resolve(cfg.AppIdRef)
	if d.appId == "" {
		d.appId = cfg.AppId
	}
	d.appKey = core.SecretResolverInstance.Resolve(cfg.AppKeyRef)
	if d.appKey == "" {
		d.appKey = cfg.AppKey
	}
	d.appSecret = core.SecretResolverInstance.Resolve(cfg.AppSecretRef)
	if d.appSecret == "" {
		d.appSecret = cfg.AppSecret
	}
}

func (d *DingTalkChannel) validateCredentials() bool {
	if d.appKey == "" || d.appSecret == "" {
		d.logger.Error("DingTalk AppKey or AppSecret is not configured; channel will not start.")
		return false
	}
	return true
}

func buildStreamURL(endpoint, ticket string) (string, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return "", errors.New("DingTalk stream endpoint is empty")
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("invalid endpoint url: %w", err)
	}
	if strings.TrimSpace(ticket) != "" {
		q := u.Query()
		q.Set("ticket", ticket)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (d *DingTalkChannel) keepAliveLoop(ctx context.Context, ws *websocket.Conn, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := ws.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (d *DingTalkChannel) processStreamMessages(ctx context.Context, ws *websocket.Conn) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		msgType, data, err := ws.Read(ctx)
		if err != nil {
			var closeErr websocket.CloseError
			if errors.As(err, &closeErr) {
				return fmt.Errorf("websocket closed (%d): %s", closeErr.Code, closeErr.Reason)
			}
			return fmt.Errorf("read websocket message: %w", err)
		}

		if msgType != websocket.MessageText {
			d.logger.Debug("DingTalk stream received non-text frame; skipping", "type", msgType)
			continue
		}

		if err := d.handleStreamEnvelope(ctx, ws, data); err != nil {
			d.logger.Warn("DingTalk stream envelope processing error",
				"err", err,
				"payload", string(data),
			)
		}
	}
}

func (d *DingTalkChannel) handleStreamEnvelope(ctx context.Context, ws *websocket.Conn, raw []byte) error {
	var envelope struct {
		Type    string         `json:"type"`
		Headers map[string]any `json:"headers"`
		Data    any            `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("parse envelope: %w", err)
	}

	topic := getString(envelope.Headers, "topic")
	messageID := getString(envelope.Headers, "messageId")

	if topic == "/v1.0/im/bot/messages/get" {
		return d.handleRobotCallback(ctx, ws, envelope.Data, messageID)
	}

	if strings.EqualFold(envelope.Type, "SYSTEM") {
		if strings.EqualFold(topic, "ping") {
			opaque := buildPingOpaqueResponse(raw)
			return sendStreamResponse(ctx, ws, messageID, 200, "OK", opaque)
		}
		return nil
	}

	if strings.EqualFold(envelope.Type, "EVENT") {
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"status":"SUCCESS","message":"success"}`)
	}

	if strings.EqualFold(envelope.Type, "CALLBACK") {
		return sendStreamResponse(ctx, ws, messageID, 404, "topic not supported", `{"response": null}`)
	}

	d.logger.Debug("DingTalk stream envelope ignored", "type", envelope.Type, "topic", topic)
	return nil
}

func (d *DingTalkChannel) handleRobotCallback(ctx context.Context, ws *websocket.Conn, rawData any, messageID string) error {
	dataJSONStr, ok := rawData.(string)
	if !ok || strings.TrimSpace(dataJSONStr) == "" {
		return sendStreamResponse(ctx, ws, messageID, 400, "empty data", `{"response": null}`)
	}

	var data map[string]any
	if err := json.Unmarshal([]byte(dataJSONStr), &data); err != nil {
		return sendStreamResponse(ctx, ws, messageID, 400, "invalid data json", `{"response": null}`)
	}

	cfg := d.GetEffectiveConfig()
	conversationID := getString(data, "conversationId")
	senderID := getString(data, "senderId")
	if senderID == "" {
		senderID = getString(data, "senderStaffId")
	}
	senderNick := getString(data, "senderNick")
	conversationType := getString(data, "conversationType")
	msgID := getString(data, "msgId")
	text := readDingTalkText(data)
	msgType := getString(data, "msgtype")
	if msgType == "" {
		msgType = getString(data, "msgType")
	}
	if msgType == "" {
		msgType = "text"
	}

	if botId := getString(data, "chatbotUserId"); botId != "" {
		d.lifecycleMu.Lock()
		d.botUserId = botId
		d.lifecycleMu.Unlock()
	}

	if msgID != "" && !d.tryClaimDedup(msgID) {
		d.logger.Debug("DingTalk duplicate message suppressed", "msgId", msgID)
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
	}

	var replyToMessageID string
	if getBool(data, "isReplyMsg") {
		if replied, ok := data["repliedMsg"].(map[string]any); ok {
			replyToMessageID = getString(replied, "msgId")
		}
	}

	mediaText, err := d.downloadDingTalkMedia(ctx, data, msgType, msgID)
	if err != nil {
		return err
	}

	if strings.TrimSpace(text) == "" && strings.TrimSpace(mediaText) == "" {
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
	}

	if strings.TrimSpace(senderID) == "" {
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
	}

	isGroup := conversationType == "2"
	if isGroup {
		if strings.EqualFold(cfg.GroupPolicy, "disabled") {
			d.logger.Debug("DingTalk group message dropped (GroupPolicy=disabled)")
			return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
		}
		if strings.EqualFold(cfg.GroupPolicy, "allowlist") && !isAllowed(conversationID, cfg.AllowedGroupIds) {
			d.logger.Debug("DingTalk message from non-allowlisted group dropped", "groupId", conversationID)
			return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
		}
	}

	if !isAllowed(senderID, cfg.AllowedGroupIds) {
		d.logger.Debug("DingTalk message from non-allowlisted user dropped", "userId", senderID)
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
	}

	isInAtList := getBool(data, "isInAtList")
	if isGroup && cfg.RequireMentionInGroup && !isInAtList {
		d.logger.Debug("DingTalk group message dropped (RequireMentionInGroup=true and bot not mentioned)")
		return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
	}

	finalText := text
	if strings.TrimSpace(mediaText) != "" {
		if strings.TrimSpace(finalText) == "" {
			finalText = mediaText
		} else {
			finalText = finalText + "\n" + mediaText
		}
	}

	if cfg.MaxInboundChars > 0 && len([]rune(finalText)) > cfg.MaxInboundChars {
		runes := []rune(finalText)
		finalText = string(runes[:cfg.MaxInboundChars])
	}

	sessionWebhook := getString(data, "sessionWebhook")
	sessionWebhookExpiredTime := getNullableInt64(data, "sessionWebhookExpiredTime")
	d.cacheSessionHook(senderID, conversationID, sessionWebhook, sessionWebhookExpiredTime)

	var mentions []string
	if atUsers, ok := data["atUsers"].([]any); ok {
		for _, item := range atUsers {
			if m, ok := item.(map[string]any); ok {
				if id := strings.TrimSpace(getString(m, "dingtalkId")); id != "" {
					mentions = append(mentions, id)
				}
			}
		}
	}

	inbound := &core.InboundMessage{
		ChannelId:        d.ChannelId(),
		SenderId:         senderID,
		SenderName:       senderNick,
		Text:             finalText,
		MessageId:        msgID,
		ReplyToMessageId: replyToMessageID,
		IsGroup:          isGroup,
		GroupId:          ternary(isGroup, conversationID, ""),
		MentionedIds:     mentions,
		MediaType:        msgType,
	}

	if d.onMessageHandler != nil {
		if err := d.onMessageHandler(ctx, inbound); err != nil {
			return err
		}
	}

	return sendStreamResponse(ctx, ws, messageID, 200, "OK", `{"response": null}`)
}

func (d *DingTalkChannel) downloadDingTalkMedia(
	ctx context.Context,
	data map[string]any,
	msgType string,
	msgID string,
) (string, error) {
	downloadCode := extractString(data, "downloadCode")
	if downloadCode == "" {
		if content, ok := data["content"].(map[string]any); ok {
			downloadCode = extractString(content, "downloadCode")
		}
	}

	if downloadCode == "" {
		return "", nil
	}

	// Download media via DingTalk file download API
	downloadURL := fmt.Sprintf(
		"%s/v1.0/media/download?downloadCode=%s",
		strings.TrimRight(DingTalkBase, "/"),
		url.QueryEscape(downloadCode),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		d.logger.Warn("failed to create DingTalk media request", "msgId", msgID, "err", err)
		return "", nil
	}

	d.stateMu.RLock()
	token := d.accessToken
	d.stateMu.RUnlock()

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := d.httpclient.Do(req)
	if err != nil {
		d.logger.Warn("failed to download DingTalk media", "msgId", msgID, "err", err)
		return "", nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		d.logger.Debug("DingTalk media download failed", "msgId", msgID, "status", resp.StatusCode)
		return "", nil
	}

	contentType := ""
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		if parsed, _, parseErr := mime.ParseMediaType(ct); parseErr == nil {
			contentType = strings.ToLower(parsed)
		} else {
			contentType = strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
		}
	}

	ext := resolveMediaExtension(contentType, msgType)

	mediaTempDir := filepath.Join(os.TempDir(), "openclaw_dingtalk")
	if err := os.MkdirAll(mediaTempDir, 0o755); err != nil {
		d.logger.Warn("failed to create media temp directory", "msgId", msgID, "dir", mediaTempDir, "err", err)
		return "", nil
	}

	fileName := strings.ReplaceAll(uuid.New().String(), "-", "") + ext
	filePath := filepath.Join(mediaTempDir, fileName)

	file, err := os.Create(filePath)
	if err != nil {
		d.logger.Warn("failed to create media file", "msgId", msgID, "path", filePath, "err", err)
		return "", nil
	}

	if _, err := io.Copy(file, resp.Body); err != nil {
		_ = file.Close()
		_ = os.Remove(filePath)
		d.logger.Warn("failed to save DingTalk media content", "msgId", msgID, "path", filePath, "err", err)
		return "", nil
	}

	if err := file.Close(); err != nil {
		d.logger.Warn("failed to close media file", "msgId", msgID, "path", filePath, "err", err)
		return "", nil
	}

	d.logger.Info("DingTalk media downloaded", "msgId", msgID, "path", filePath)

	if msgType == "picture" || msgType == "image" {
		return fmt.Sprintf("[IMAGE_PATH:%s]", filePath), nil
	}
	return fmt.Sprintf("[FILE_PATH:%s]", filePath), nil
}

func resolveMediaExtension(contentType, msgType string) string {
	switch contentType {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	default:
		if msgType == "picture" || msgType == "image" {
			return ".jpg"
		}
		return ".bin"
	}
}

func extractString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	val, ok := m[key]
	if !ok || val == nil {
		return ""
	}
	s, ok := val.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}
func (d *DingTalkChannel) cacheSessionHook(senderId string, conversationId string, webhookUrl string, sessionWebhookExpiredTime *int64) {
	if webhookUrl == "" {
		return
	}

	var expiresAtUtc time.Time
	if sessionWebhookExpiredTime != nil {
		expiresAtUtc = time.UnixMicro(*sessionWebhookExpiredTime)
	}

	state := SessionWebhookState{
		WebhookUrl:   webhookUrl,
		ExpiresAtUtc: expiresAtUtc,
	}

	if conversationId != "" {
		d.stateMu.Lock()
		d.sessionWebhooks[conversationId] = state
		d.stateMu.Unlock()
	}
	if senderId != "" {
		d.stateMu.Lock()
		d.sessionWebhooks[senderId] = state
		d.stateMu.Unlock()
	}
}

func sendStreamResponse(ctx context.Context, ws *websocket.Conn, messageID string, code int, message, data string) error {
	if strings.TrimSpace(messageID) == "" {
		return nil
	}

	resp := DingTalkStreamResponse{
		Code:    code,
		Message: message,
		Headers: DingTalkStreamResponseHeaders{
			MessageId:   messageID,
			ContentType: "application/json",
		},
		Data: data,
	}

	payload, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("marshal stream response: %w", err)
	}

	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return ws.Write(writeCtx, websocket.MessageText, payload)
}

func buildPingOpaqueResponse(raw []byte) string {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err == nil {
		if d, ok := root["data"]; ok && d != nil {
			if b, err := json.Marshal(d); err == nil {
				return string(b)
			}
		}
	}
	return "{}"
}

func readDingTalkText(data map[string]any) string {
	if rawText, ok := data["text"]; ok {
		switch v := rawText.(type) {
		case string:
			return v
		case map[string]any:
			return getString(v, "content")
		}
	}
	return getString(data, "content")
}

func (d *DingTalkChannel) tryClaimDedup(msgId string) bool {
	now := time.Now().UTC().UnixMilli()

	d.stateMu.Lock()
	defer d.stateMu.Unlock()

	if expMs, ok := d.dedup[msgId]; ok && expMs > now {
		return false
	}

	d.dedup[msgId] = now + DedupTtlMs

	if len(d.dedup) > DedupMaxSize {
		d.evictExpiredDedup(now)
	}

	return true
}

func (d *DingTalkChannel) evictExpiredDedup(now int64) {
	for key, expMs := range d.dedup {
		if expMs <= now {
			delete(d.dedup, key)
		}
	}
}

func isAllowed(id string, allowlist []string) bool {
	if len(allowlist) == 0 {
		return true
	}

	return slices.Contains(allowlist, id)
}

func getString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func getNullableInt64(m map[string]any, key string) *int64 {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch n := v.(type) {
	case float64:
		val := int64(n)
		return &val
	case int64:
		return &n
	}
	return nil
}

func ternary[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
