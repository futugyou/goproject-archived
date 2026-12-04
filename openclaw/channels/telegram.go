package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	panic("unimplemented")
}

func (t *TelegramChannel) Start(ctx context.Context) error {
	panic("unimplemented")
}

func (t *TelegramChannel) Close(ctx context.Context) error {
	panic("unimplemented")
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
func (t *TelegramChannel) sendMessage(ctx context.Context, chatId TelegramChatId, text string, replyToMessageId *int) error {
	payload := TelegramMessagePayload{
		TelegramChatId:   &chatId,
		Text:             text,
		ReplyToMessageId: replyToMessageId,
	}
	if err := t.postTelegramAPI(ctx, "sendMessage", payload); err != nil {
		return err
	}
	t.logger.Info(fmt.Sprintf("Sent Telegram message to %s", chatId))
	return nil
}

func (t *TelegramChannel) sendMedia(ctx context.Context, chatId TelegramChatId, request *TelegramMediaRequest, caption string, replyToMessageId *int) error {
	payload := &TelegramMediaPayload{
		TelegramChatId:   &chatId,
		Caption:          caption,
		ReplyToMessageId: replyToMessageId,
	}
	request.Apply(payload)

	if err := t.postTelegramAPI(ctx, request.MethodName, payload); err != nil {
		return err
	}
	t.logger.Info(fmt.Sprintf("Sent Telegram %s to %s", request.MediaType, chatId))
	return nil
}

func (t *TelegramChannel) postTelegramAPI(ctx context.Context, method string, payload any) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/%s", t.botToken, method)

	content, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(content))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("telegram API request failed (HTTP %d)", resp.StatusCode)
	}

	var apiResp struct {
		Ok          bool   `json:"ok"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return err
	}
	if !apiResp.Ok {
		return fmt.Errorf("telegram API error (%d): %s", apiResp.ErrorCode, apiResp.Description)
	}

	return nil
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
			if err := t.sendMessage(ctx, chatid, string(chunk), messageId); err != nil {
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
		if err := t.sendMedia(ctx, chatid, &request, cap, messageId); err != nil {
			return err
		}
		deliveredParts++
	}

	if caption != "" && !captionSentAsCaption {
		for _, chunk := range util.ChunkText(caption, t.maxMessageChars) {
			if err := t.sendMessage(ctx, chatid, chunk, nil); err != nil {
				return err
			}
			deliveredParts++
		}
	}

	// If caption was truncated, send remainder as a follow-up message.
	if captionSentAsCaption && caption != "" && len(caption) > t.maxCaptionChars {
		var rest = caption[(t.maxCaptionChars - 1):]
		for _, chunk := range util.ChunkText(rest, t.maxMessageChars) {
			if err := t.sendMessage(ctx, chatid, chunk, nil); err != nil {
				return err
			}
			deliveredParts++
		}
	}
	return nil
}
