package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/futugyou/openclaw/core"
	"github.com/futugyou/openclaw/util"
)

type CreateMessageRequest struct {
	Content string `json:"content"`
}

type Interaction struct {
	ID        string             `json:"id,omitempty"`
	Type      int                `json:"type"`
	Data      *InteractionData   `json:"data,omitempty"`
	GuildID   string             `json:"guild_id,omitempty"`
	ChannelID string             `json:"channel_id,omitempty"`
	Member    *InteractionMember `json:"member,omitempty"`
	User      *InteractionUser   `json:"user,omitempty"`
	Token     string             `json:"token,omitempty"`
}

type InteractionData struct {
	Name    string              `json:"name,omitempty"`
	Options []InteractionOption `json:"options,omitempty"`
}

type InteractionOption struct {
	Name  string          `json:"name,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

type InteractionMember struct {
	User *InteractionUser `json:"user,omitempty"`
}

type InteractionUser struct {
	ID       string `json:"id,omitempty"`
	Username string `json:"username,omitempty"`
}

type InteractionResponse struct {
	Type int                      `json:"type"`
	Data *InteractionResponseData `json:"data,omitempty"`
}

type InteractionResponseData struct {
	Content string `json:"content,omitempty"`
}

var _ core.IChannelAdapter = (*DiscordChannel)(nil)

type DiscordChannel struct {
	config           core.DiscordChannelConfig
	httpclient       *http.Client
	logger           *slog.Logger
	onMessageHandler core.ChannelMessageHandler

	apiBase                     string
	gatewayUrl                  string
	gatewayIntentGuildMessages  int
	gatewayIntentDirectMessages int
	gatewayIntentMessageContent int
	maximumRetryDelay           time.Duration
	discardRetry                DiscardRetry
	botToken                    string
	applicationId               string
	ownsHttp                    bool

	lifecycleMu sync.Mutex
	cancelFunc  context.CancelFunc
	done        chan struct{}

	stateMu          sync.RWMutex
	lastSequence     int
	sessionId        string
	resumeGatewayUrl string
	cancelHeartbeat  context.CancelFunc
	ws               *websocket.Conn
}

type DiscardRetry func(ctx context.Context, delay time.Duration) error

func NewDiscordChannel(config core.DiscordChannelConfig, httpclient *http.Client, logger *slog.Logger, discardRetry DiscardRetry) (*DiscordChannel, error) {
	ownsHttp := httpclient == nil
	if httpclient == nil {
		httpclient = http.DefaultClient
	}
	if logger == nil {
		logger = slog.Default()
	}
	tokenSource := core.SecretResolverInstance.Resolve(config.BotTokenRef)
	if tokenSource == "" {
		tokenSource = config.BotToken
	}
	if tokenSource == "" {
		return nil, errors.New("Discord bot token not configured or missing from environment.")
	}
	applicationId := core.SecretResolverInstance.Resolve(config.ApplicationIdRef)
	if applicationId == "" {
		applicationId = config.ApplicationId
	}
	return &DiscordChannel{
		config:                      config,
		httpclient:                  httpclient,
		logger:                      logger,
		apiBase:                     "https://discord.com/api/v10",
		gatewayUrl:                  "wss://gateway.discord.gg/?v=10&encoding=json",
		gatewayIntentGuildMessages:  1 << 9,
		gatewayIntentDirectMessages: 1 << 12,
		gatewayIntentMessageContent: 1 << 15,
		maximumRetryDelay:           5 * time.Minute,
		discardRetry:                discardRetry,
		ownsHttp:                    ownsHttp,
		botToken:                    tokenSource,
		applicationId:               applicationId,
	}, nil
}

func (d *DiscordChannel) ChannelType() string {
	return "discord"
}

func (d *DiscordChannel) ChannelId() string {
	return "discord"
}

func (d *DiscordChannel) Close(ctx context.Context) error {
	d.lifecycleMu.Lock()
	cancel, done := d.detachLoopLocked()
	d.lifecycleMu.Unlock()

	d.stopAndWait(ctx, cancel, done)
	return nil
}

func (d *DiscordChannel) registerSlashCommands(ctx context.Context) {
	commandName := d.config.SlashCommandPrefix
	payload := fmt.Sprintf(`[{"name":"%s","description":"Send a message to OpenClaw","type":1,"options":[{"name":"message","description":"Your message","type":3,"required":true}]}]`, commandName)

	url := fmt.Sprintf("%s/applications/%s/commands", d.apiBase, d.applicationId)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewBuffer([]byte(payload)))
	if err != nil {
		d.logger.Warn(fmt.Sprintf("Failed to register Discord slash commands: %s.", err.Error()))
		return
	}

	req.Header.Set("Authorization", "Bot "+d.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.httpclient.Do(req)
	if err != nil {
		d.logger.Warn(fmt.Sprintf("Failed to register Discord slash commands: %s.", err.Error()))
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		d.logger.Warn(fmt.Sprintf("Failed to register Discord slash commands: %d.", resp.StatusCode))
		return
	}

	d.logger.Info(fmt.Sprintf("Registered Discord slash command '/%s'.", commandName))
}

func (d *DiscordChannel) detachLoopLocked() (context.CancelFunc, chan struct{}) {
	cancel := d.cancelFunc
	done := d.done
	d.cancelFunc = nil
	d.done = nil
	return cancel, done
}

func (d *DiscordChannel) stopAndWait(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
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

func (d *DiscordChannel) GetMessageReceivedHandler() core.ChannelMessageHandler {
	return d.onMessageHandler
}

func (d *DiscordChannel) SetMessageReceivedHandler(handler core.ChannelMessageHandler) {
	d.onMessageHandler = handler
}

func (d *DiscordChannel) Start(pctx context.Context) error {
	d.lifecycleMu.Lock()
	defer d.lifecycleMu.Unlock()

	if d.config.RegisterSlashCommands && d.applicationId != "" {
		d.registerSlashCommands(pctx)
	}

	ctx, cancel := context.WithCancel(pctx)
	done := make(chan struct{})

	d.cancelFunc = cancel
	d.done = done

	go d.runGatewayloop(ctx, done)
	return nil
}

func (d *DiscordChannel) runGatewayloop(ctx context.Context, done chan struct{}) {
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

		d.logger.Warn("Discord Gateway disconnected",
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

func (d *DiscordChannel) runOnce(ctx context.Context) error {
	d.stateMu.RLock()
	wsURL := d.resumeGatewayUrl
	d.stateMu.RUnlock()
	if wsURL == "" {
		wsURL = d.gatewayUrl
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

	ws.SetReadLimit(4 << 20)

	d.logger.Info("Discord WebSocket connected")
	return d.processDiscordGatewayMessages(ctx, ws)
}

func (d *DiscordChannel) processDiscordGatewayMessages(ctx context.Context, ws *websocket.Conn) error {
	var hbCancel context.CancelFunc
	defer func() {
		if hbCancel != nil {
			hbCancel()
		}
	}()

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		msgType, data, err := ws.Read(ctx)
		if err != nil {
			if closeErr, ok := errors.AsType[websocket.CloseError](err); ok {
				return fmt.Errorf("websocket closed (%d): %s", closeErr.Code, closeErr.Reason)
			}
			return fmt.Errorf("read websocket message: %w", err)
		}

		if msgType != websocket.MessageText {
			d.logger.Debug("Discord Gateway received non-text frame; skipping", "type", msgType)
			continue
		}

		if err := d.handlePayload(ctx, ws, data, &hbCancel); err != nil {
			d.logger.Warn("Discord Gateway processing error",
				"err", err,
				"payload", string(data),
			)
		}
	}
}

// GatewayPayload 表示 Discord Gateway 接收到的顶层 JSON 消息。
type GatewayPayload struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d,omitempty"`
	S  *int            `json:"s,omitempty"`
	T  *string         `json:"t,omitempty"`
}

// HelloData 对应 Op 10 (Hello) 的载荷。
type HelloData struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

// ReadyData 对应 Dispatch 事件 READY 的载荷。
type ReadyData struct {
	SessionId        string  `json:"session_id"`
	ResumeGatewayURL *string `json:"resume_gateway_url,omitempty"`
}

// MessageCreateData 对应 Dispatch 事件 MESSAGE_CREATE 的载荷。
type MessageCreateData struct {
	Id               string            `json:"id"`
	ChannelId        string            `json:"channel_id"`
	GuildId          *string           `json:"guild_id,omitempty"`
	Author           User              `json:"author"`
	Content          string            `json:"content"`
	MessageReference *MessageReference `json:"message_reference,omitempty"`
	Thread           *Channel          `json:"thread,omitempty"`
	Position         *int              `json:"position,omitempty"`
}

// User 表示消息发送者信息。
type User struct {
	Id  string `json:"id"`
	Bot bool   `json:"bot,omitempty"`
}

// MessageReference 表示引用/回复消息的元数据。
type MessageReference struct {
	MessageId *string `json:"message_id,omitempty"`
	ChannelId *string `json:"channel_id,omitempty"`
	GuildId   *string `json:"guild_id,omitempty"`
}

// Channel 表示频道或子区（Thread）信息。
type Channel struct {
	Id   string  `json:"id"`
	Name *string `json:"name,omitempty"`
}

func (d *DiscordChannel) handlePayload(ctx context.Context, ws *websocket.Conn, data []byte, hbCancel *context.CancelFunc) error {
	var payload GatewayPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("parse gateway payload: %w", err)
	}

	if payload.S != nil {
		d.stateMu.Lock()
		d.lastSequence = *payload.S
		d.stateMu.Unlock()
	}

	switch payload.Op {
	case 10: // Hello
		return d.handleHello(ctx, ws, payload.D, hbCancel)

	case 0: // Dispatch
		eventName := ""
		if payload.T != nil {
			eventName = *payload.T
		}
		return d.handleDispatch(ctx, ws, eventName, payload.D)

	case 7: // Reconnect
		d.logger.Info("Discord Gateway requested reconnect.")
		return nil

	case 9: // Invalid Session
		d.stateMu.Lock()
		d.sessionId = ""
		d.lastSequence = 0
		d.stateMu.Unlock()

		delay := time.Duration(rand.IntN(4000)+1000) * time.Millisecond
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
		return d.sendIdentify(ctx, ws)

	case 11: // Heartbeat ACK
		return nil
	}

	return nil
}

func (d *DiscordChannel) handleHello(ctx context.Context, ws *websocket.Conn, rawData json.RawMessage, hbCancel *context.CancelFunc) error {
	var hello HelloData
	if err := json.Unmarshal(rawData, &hello); err != nil {
		return fmt.Errorf("parse hello payload: %w", err)
	}

	if hbCancel != nil {
		if *hbCancel != nil {
			(*hbCancel)()
		}
		var hbCtx context.Context
		hbCtx, *hbCancel = context.WithCancel(ctx)
		go d.startHeartbeatLoop(hbCtx, ws, time.Duration(hello.HeartbeatInterval)*time.Millisecond)
	}

	d.stateMu.RLock()
	sessionId := d.sessionId
	d.stateMu.RUnlock()
	if sessionId != "" {
		return d.sendResume(ctx, ws)
	}
	return d.sendIdentify(ctx, ws)
}

func (d *DiscordChannel) startHeartbeatLoop(ctx context.Context, ws *websocket.Conn, duration time.Duration) {
	if err := d.runHeartbeat(ctx, ws, duration); err != nil && !errors.Is(err, context.Canceled) {
		d.logger.Warn("Discord Gateway heartbeat stopped", "err", err)
	}
}

func (d *DiscordChannel) handleDispatch(ctx context.Context, _ *websocket.Conn, eventName string, data json.RawMessage) error {
	switch eventName {
	case "READY":
		var ready ReadyData
		if err := json.Unmarshal(data, &ready); err != nil {
			return fmt.Errorf("parse READY payload: %w", err)
		}

		d.stateMu.Lock()
		d.sessionId = ready.SessionId
		d.resumeGatewayUrl = util.Deref(ready.ResumeGatewayURL)
		d.stateMu.Unlock()

		d.logger.Info("Discord Gateway ready.", "session_id", ready.SessionId)

	case "MESSAGE_CREATE":
		var msg MessageCreateData
		if err := json.Unmarshal(data, &msg); err != nil {
			return fmt.Errorf("parse MESSAGE_CREATE payload: %w", err)
		}
		return d.handleMessageCreate(ctx, msg)
	}
	return nil
}

func (d *DiscordChannel) handleMessageCreate(ctx context.Context, data MessageCreateData) error {
	if data.Author.Bot {
		return nil
	}
	if data.Author.Id == "" || data.Content == "" {
		return nil
	}

	if len(d.config.AllowedGuildIds) > 0 && data.GuildId != nil && *data.GuildId != "" {
		if !slices.Contains(d.config.AllowedGuildIds, *data.GuildId) {
			return nil
		}
	}

	if len(d.config.AllowedChannelIds) > 0 && data.ChannelId != "" {
		if !slices.Contains(d.config.AllowedChannelIds, data.ChannelId) {
			return nil
		}
	}

	if len(d.config.AllowedFromUserIds) > 0 {
		if !slices.Contains(d.config.AllowedFromUserIds, data.Author.Id) {
			return nil
		}
	}

	text := data.Content
	if d.config.MaxInboundChars > 0 {
		runes := []rune(text)
		if len(runes) > d.config.MaxInboundChars {
			text = string(runes[:d.config.MaxInboundChars])
		}
	}

	isThread := data.Thread != nil || data.Position != nil
	isDM := data.GuildId == nil

	var sessionId string
	if isThread && data.ChannelId != "" {
		sessionId = "discord:thread:" + data.ChannelId
	} else if data.ChannelId != "" {
		sessionId = "discord:" + data.ChannelId + ":" + data.Author.Id
	}

	var replyToId string
	if data.MessageReference != nil && data.MessageReference.MessageId != nil {
		replyToId = util.Deref(data.MessageReference.MessageId)
	}

	inbound := &core.InboundMessage{
		ChannelId:        "discord",
		SenderId:         data.Author.Id,
		SessionId:        sessionId,
		Text:             text,
		MessageId:        data.Id,
		ReplyToMessageId: replyToId,
		IsGroup:          !isDM,
		GroupId:          util.Deref(data.GuildId),
	}

	if d.onMessageHandler != nil {
		return d.onMessageHandler(ctx, inbound)
	}
	return nil
}

func (d *DiscordChannel) sendIdentify(ctx context.Context, ws *websocket.Conn) error {
	d.stateMu.RLock()
	botToken := d.botToken
	d.stateMu.RUnlock()

	intents := d.gatewayIntentGuildMessages | d.gatewayIntentDirectMessages | d.gatewayIntentMessageContent
	payload := "{\"op\":2,\"d\":{\"token\":\"" + botToken + "\",\"intents\":" + strconv.Itoa(intents) + ",\"properties\":{\"os\":\"linux\",\"browser\":\"openclaw\",\"device\":\"openclaw\"}}}"
	return ws.Write(ctx, websocket.MessageText, []byte(payload))
}

func (d *DiscordChannel) sendResume(ctx context.Context, ws *websocket.Conn) error {
	d.stateMu.RLock()
	botToken := d.botToken
	sessionId := d.sessionId
	lastSequence := d.lastSequence
	d.stateMu.RUnlock()

	payload := "{\"op\":6,\"d\":{\"token\":\"" + botToken + "\",\"session_id\":\"" + sessionId + "\",\"seq\":" + strconv.Itoa(lastSequence) + "}}"
	return ws.Write(ctx, websocket.MessageText, []byte(payload))
}

func (d *DiscordChannel) runHeartbeat(ctx context.Context, ws *websocket.Conn, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	// Wait for the initial heartbeat interval before sending the first op 1 payload.
	select {
	case <-timer.C:
	case <-ctx.Done():
		return ctx.Err()
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		d.stateMu.Lock()
		lastSequence := d.lastSequence
		d.stateMu.Unlock()

		if err := d.sendGatewayPayload(ctx, ws, 1, lastSequence); err != nil {
			return err
		}

		// Reset the timer safely after reading from timer.C.
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(duration)

		select {
		case <-timer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (d *DiscordChannel) sendGatewayPayload(ctx context.Context, ws *websocket.Conn, op int, data int) error {
	o := strconv.Itoa(op)
	if o == "" {
		o = "null"
	}

	payload := fmt.Sprintf("{{\"op\":%s,\"d\":%d}}", o, data)
	return ws.Write(ctx, websocket.MessageText, []byte(payload))
}

func (d *DiscordChannel) Send(ctx context.Context, outbound *core.OutboundMessage) error {
	retryDelay := d.discardRetry
	if retryDelay == nil {
		retryDelay = sleepWithContext
	}

	acceptedParts := 0
	return d.sendCore(ctx, outbound, &acceptedParts, retryDelay)
}

func (d *DiscordChannel) sendCore(ctx context.Context, outbound *core.OutboundMessage, acceptedParts *int, retryDelay func(context.Context, time.Duration) error) error {
	if strings.TrimSpace(outbound.Text) == "" {
		return errors.New("Discord message is empty.")
	}

	markers, remaining := core.MediaMarkerExtract(outbound.Text)
	if len(markers) > 0 {
		return errors.New("Discord media delivery is not supported by this adapter.")
	}

	text := outbound.Text
	if strings.TrimSpace(remaining) != "" {
		text = remaining
	}

	units := []rune(text)
	for offset := 0; offset < len(units); {
		length := min(200, len(units)-offset)
		if offset+length < len(units) &&
			util.IsHighSurrogate(units[offset+length-1]) &&
			util.IsLowSurrogate(units[offset+length]) {
			length--
		}

		chunk := string(units[offset : offset+length])
		payload := CreateMessageRequest{Content: chunk}

		for attempt := 1; attempt <= 2; attempt++ {
			resp, err := d.sendMessageRequest(ctx, outbound.RecipientId, payload)
			if err != nil {
				return err
			}

			var retryAfter *time.Duration
			if resp.StatusCode == http.StatusTooManyRequests {
				retryAfter = d.readRetryAfter(ctx, resp)
			}

			if resp.StatusCode == http.StatusTooManyRequests && *acceptedParts > 0 && attempt == 1 {
				_ = resp.Body.Close()

				delay := 500 * time.Millisecond
				if retryAfter != nil {
					delay = *retryAfter
				}
				if delay > d.maximumRetryDelay {
					return fmt.Errorf("Discord requested a retry delay longer than %.0f minutes.", d.maximumRetryDelay.Minutes())
				}
				if err := retryDelay(ctx, delay); err != nil {
					return err
				}
				continue
			}

			err = checkHTTPResponse(resp, retryAfter)
			_ = resp.Body.Close()
			if err != nil {
				return err
			}
			break
		}

		*acceptedParts++
		offset += length
	}

	return nil
}

func (d *DiscordChannel) sendMessageRequest(
	ctx context.Context,
	recipientID string,
	payload CreateMessageRequest,
) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/channels/%s/messages", strings.TrimRight(d.apiBase, "/"), recipientID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bot "+d.botToken)
	req.Header.Set("Content-Type", "application/json")

	client := d.httpclient
	if client == nil {
		client = http.DefaultClient
	}
	return client.Do(req)
}

func checkHTTPResponse(resp *http.Response, retryAfter *time.Duration) error {
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		return nil
	}
	if retryAfter == nil {
		retryAfter = parseRetryAfterHeader(resp.Header)
	}

	return fmt.Errorf("Provider returned HTTP %d.", resp.StatusCode)
}

func (d *DiscordChannel) readRetryAfter(ctx context.Context, resp *http.Response) *time.Duration {
	if d := parseRetryAfterHeader(resp.Header); d != nil {
		return d
	}

	if resp.Body == nil {
		return nil
	}

	// 读取并回填 body，方便后续无需再次读取
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	if err != nil || ctx.Err() != nil {
		return nil
	}

	var payload struct {
		RetryAfter *float64 `json:"retry_after"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.RetryAfter == nil {
		return nil
	}

	seconds := *payload.RetryAfter
	if seconds < 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil
	}
	if seconds > d.maximumRetryDelay.Seconds() {
		d := d.maximumRetryDelay + time.Second
		return &d
	}

	a := time.Duration(seconds * float64(time.Second))
	return &a
}

func parseRetryAfterHeader(h http.Header) *time.Duration {
	val := strings.TrimSpace(h.Get("Retry-After"))
	if val == "" {
		return nil
	}

	if sec, err := strconv.ParseFloat(val, 64); err == nil && sec >= 0 {
		d := time.Duration(sec * float64(time.Second))
		return &d
	}

	if t, err := http.ParseTime(val); err == nil {
		d := time.Until(t)
		return &d
	}

	return nil
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
