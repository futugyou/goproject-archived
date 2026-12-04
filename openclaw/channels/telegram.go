package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/futugyou/openclaw/core"
	"github.com/futugyou/openclaw/util"
)

type EnqueueHandler func(ctx context.Context, payload *core.InboundMessage) error
type TelegramUpdateProcessor func(ctx context.Context, payload string, enqueue EnqueueHandler) error

type TelegramChannel struct {
	config           core.TelegramChannelConfig
	httpClient       *http.Client
	logger           *slog.Logger
	botToken         string
	ownsHttp         bool
	updateProcessor  TelegramUpdateProcessor
	delay            func(ctx context.Context, duration time.Duration) error
	onMessageHandler core.ChannelMessageHandler

	maxMessageChars           int
	maxCaptionChars           int
	maxPollingBackoffSeconds  int
	conflictRetryFloorSeconds int
}

func NewTelegramChannel(
	config core.TelegramChannelConfig,
	logger *slog.Logger,
	httpClient *http.Client,
	updateProcessor TelegramUpdateProcessor,
	delay func(ctx context.Context, duration time.Duration) error) (*TelegramChannel, error) {
	if logger == nil {
		logger = slog.Default()
	}

	tokenSource := core.SecretResolverInstance.Resolve(config.BotTokenRef)
	if tokenSource == "" {
		tokenSource = config.BotToken
	}

	if tokenSource == "" {
		return nil, errors.New("Telegram bot token not configured or missing from environment.")
	}

	channel := &TelegramChannel{
		config:                    config,
		logger:                    logger,
		httpClient:                httpClient,
		ownsHttp:                  httpClient == nil,
		updateProcessor:           updateProcessor,
		delay:                     delay,
		botToken:                  tokenSource,
		maxMessageChars:           4096,
		maxCaptionChars:           1024,
		maxPollingBackoffSeconds:  60,
		conflictRetryFloorSeconds: 30,
	}
	if channel.httpClient == nil {
		channel.httpClient = &http.Client{}
	}

	return channel, nil
}

func (t *TelegramChannel) ChannelId() string {
	return "telegram"
}

func (t *TelegramChannel) ChannelType() string {
	return "telegram"
}

func (t *TelegramChannel) GetMessageReceivedHandler() core.ChannelMessageHandler {
	return t.onMessageHandler
}

func (t *TelegramChannel) SetMessageReceivedHandler(handler core.ChannelMessageHandler) {
	t.onMessageHandler = handler
}

func (t *TelegramChannel) Close(ctx context.Context) error {
	return nil
}

func (t *TelegramChannel) tryParseReplyToMessageId(value string) *int {
	if value == "" {
		return nil
	}

	messageId, err := strconv.Atoi(value)
	if err == nil {
		return &messageId
	}

	t.logger.Warn(fmt.Sprintf("Telegram ReplyToMessageId '%s' is not numeric and will be ignored.", value))
	return &messageId
}

func (t *TelegramChannel) Send(ctx context.Context, outbound *core.OutboundMessage) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if outbound.Text != "" {
		return errors.New("Telegram message is empty.")
	}

	chatid, ok := NewTelegramChatId(outbound.RecipientId)
	if !ok {
		return errors.New("Telegram recipient is invalid.")
	}

	deliveredParts := 0
	replyToMessageId := t.tryParseReplyToMessageId(outbound.ReplyToMessageId)
	markers, remaining := core.MediaMarkerExtract(outbound.Text)

	media := []TelegramMediaRequest{}
	for _, marker := range markers {
		request := TryCreateTelegramMediaRequest(marker)
		if request != nil {
			media = append(media, *request)
		}
	}

	if len(media) != len(markers) {
		return errors.New("Telegram message contains unsupported media.")
	}

	if len(media) == 0 {
		text := remaining
		if len(markers) == 0 {
			text = outbound.Text
		}

		if text == "" {
			return errors.New("Telegram message contains no supported media or text.")
		}

		first := true
		for _, chunk := range util.ChunkText(text, t.maxMessageChars) {
			messageId := replyToMessageId
			if !first {
				messageId = nil
			}
			if _, err := t.sendMessage(ctx, chatid, string(chunk), messageId); err != nil {
				return err
			}
			deliveredParts++
			first = false
		}

		return nil
	}

	caption := remaining
	captionForMedia := caption
	if caption != "" && len(caption) > t.maxCaptionChars {
		captionForMedia = caption[:t.maxCaptionChars-1] + "…"
	}

	captionSentAsCaption := false

	for i := 0; i < len(media); i++ {
		request := media[i]
		cap := ""
		if i == 0 && request.SupportsCaption {
			cap = captionForMedia
		}

		captionSentAsCaption = captionSentAsCaption || cap != ""
		messageId := replyToMessageId
		if i != 0 {
			messageId = nil
		}
		if _, err := t.sendMedia(ctx, chatid, &request, cap, messageId); err != nil {
			return err
		}
		deliveredParts++
	}

	if caption != "" && !captionSentAsCaption {
		for _, chunk := range util.ChunkText(caption, t.maxMessageChars) {
			if _, err := t.sendMessage(ctx, chatid, chunk, nil); err != nil {
				return err
			}
			deliveredParts++
		}
	}

	// If caption was truncated, send remainder as a follow-up message.
	if captionSentAsCaption && caption != "" && len(caption) > t.maxCaptionChars {
		var rest = caption[(t.maxCaptionChars - 1):]
		for _, chunk := range util.ChunkText(rest, t.maxMessageChars) {
			if _, err := t.sendMessage(ctx, chatid, chunk, nil); err != nil {
				return err
			}
			deliveredParts++
		}
	}
	return nil
}

func (t *TelegramChannel) Start(ctx context.Context) error {
	if !t.config.UsesLongPolling() {
		return nil
	}

	if t.updateProcessor == nil {
		return errors.New("Telegram long polling requires a non-nil update processor.")
	}

	if _, err := t.deleteWebhook(ctx); err != nil {
		return fmt.Errorf("failed to delete Telegram webhook: %w", err)
	}

	t.logger.Info("Telegram long polling started.")

	response, err := t.getUpdates(ctx, 0)
	if err != nil {
		return err
	}

	if values, ok := response.Result.([]any); ok {
		for _, value := range values {
			if update, ok := value.(string); ok {
				if err := t.updateProcessor(ctx, update, t.enqueueInbound); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (t *TelegramChannel) enqueueInbound(ctx context.Context, message *core.InboundMessage) error {
	if t.onMessageHandler == nil {
		return nil
	}
	return t.onMessageHandler(ctx, message)
}

type telegramAPIResponse struct {
	Ok          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
	UpdateId    int64  `json:"update_id"`
	Result      any    `json:"result"`
}

func (t *TelegramChannel) doTelegramRequest(ctx context.Context, method, rawQuery string, payload any) (telegramAPIResponse, error) {
	var apiResp telegramAPIResponse

	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/%s", t.botToken, method)
	if rawQuery != "" {
		endpoint += "?" + rawQuery
	}

	var bodyReader io.Reader
	if payload != nil {
		content, err := json.Marshal(payload)
		if err != nil {
			return apiResp, err
		}
		bodyReader = bytes.NewReader(content)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bodyReader)
	if err != nil {
		return apiResp, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return apiResp, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apiResp, fmt.Errorf("telegram API request failed (HTTP %d)", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return apiResp, err
	}
	if !apiResp.Ok {
		return apiResp, fmt.Errorf("telegram API error (%d): %s", apiResp.ErrorCode, apiResp.Description)
	}

	return apiResp, nil
}

func (t *TelegramChannel) getUpdates(ctx context.Context, offset int64) (telegramAPIResponse, error) {
	query := fmt.Sprintf(
		"offset=%d&limit=100&timeout=%d&allowed_updates=%%5B%%22message%%22%%2C%%22channel_post%%22%%2C%%22edited_message%%22%%2C%%22edited_channel_post%%22%%5D",
		offset,
		t.config.PollingTimeoutSeconds,
	)
	return t.doTelegramRequest(ctx, "getUpdates", query, nil)
}

func (t *TelegramChannel) deleteWebhook(ctx context.Context) (telegramAPIResponse, error) {
	query := fmt.Sprintf("drop_pending_updates=%t", t.config.DropPendingUpdatesOnStart)
	return t.doTelegramRequest(ctx, "deleteWebhook", query, nil)
}

func (t *TelegramChannel) sendMessage(ctx context.Context, chatId TelegramChatId, text string, replyToMessageId *int) (telegramAPIResponse, error) {
	payload := TelegramMessagePayload{
		TelegramChatId:   &chatId,
		Text:             text,
		ReplyToMessageId: replyToMessageId,
	}
	resp, err := t.doTelegramRequest(ctx, "sendMessage", "", payload)
	if err != nil {
		return resp, err
	}
	t.logger.Info(fmt.Sprintf("Sent Telegram message to %s", chatId))
	return resp, nil
}

func (t *TelegramChannel) sendMedia(ctx context.Context, chatId TelegramChatId, request *TelegramMediaRequest, caption string, replyToMessageId *int) (telegramAPIResponse, error) {
	payload := &TelegramMediaPayload{
		TelegramChatId:   &chatId,
		Caption:          caption,
		ReplyToMessageId: replyToMessageId,
	}
	request.Apply(payload)

	resp, err := t.doTelegramRequest(ctx, request.MethodName, "", payload)
	if err != nil {
		return resp, err
	}
	t.logger.Info(fmt.Sprintf("Sent Telegram %s to %s", request.MediaType, chatId))
	return resp, nil
}
