package channels

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/futugyou/openclaw/core"
)

type TelegramMessagePayload struct {
	TelegramChatId   *TelegramChatId `json:"chat_id"`
	Text             string          `json:"text"`
	ReplyToMessageId *int            `json:"reply_to_message_id,omitempty"`
}

type TelegramMediaPayload struct {
	TelegramChatId   *TelegramChatId `json:"chat_id"`
	Photo            string          `json:"photo"`
	Video            string          `json:"video"`
	Audio            string          `json:"audio"`
	Document         string          `json:"document"`
	Sticker          string          `json:"sticker"`
	Caption          string          `json:"caption"`
	ReplyToMessageId *int            `json:"reply_to_message_id,omitempty"`
}

var (
	publicUsernamePattern = regexp.MustCompile(`^@[A-Za-z][A-Za-z0-9_]{4,31}$`)

	ErrInvalidTelegramChatId     = errors.New("invalid telegram chat_id")
	ErrInvalidTelegramChatIdJSON = errors.New("telegram chat_id must be a number or string")
)

type TelegramChatId string

func NewTelegramChatId(raw string) (TelegramChatId, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}

	if _, err := strconv.ParseInt(trimmed, 10, 64); err != nil && !publicUsernamePattern.MatchString(trimmed) {
		return "", false
	}

	return TelegramChatId(trimmed), true
}

func (c TelegramChatId) String() string {
	return string(c)
}

// MarshalJSON：若可解析為 int64 則輸出 JSON 數字，否則輸出 JSON 字串
func (c TelegramChatId) MarshalJSON() ([]byte, error) {
	val := strings.TrimSpace(string(c))
	if num, err := strconv.ParseInt(val, 10, 64); err == nil {
		return []byte(strconv.FormatInt(num, 10)), nil
	}
	return json.Marshal(string(c))
}

// UnmarshalJSON：支援 JSON 數字或 JSON 字串
func (c *TelegramChatId) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return ErrInvalidTelegramChatIdJSON
	}

	// 1. 嘗試作為 JSON 字串解析
	if strings.HasPrefix(trimmed, `"`) {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidTelegramChatIdJSON, err)
		}
		*c = TelegramChatId(s)
		return nil
	}

	// 2. 嘗試作為 JSON 整數解析（int64）
	num, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidTelegramChatIdJSON, err)
	}
	*c = TelegramChatId(strconv.FormatInt(num, 10))
	return nil
}

type TelegramMediaRequest struct {
	MethodName      string
	MediaType       string
	Value           string
	SupportsCaption bool
}

func TryCreateTelegramMediaRequest(marker core.MediaMarker) *TelegramMediaRequest {
	switch marker.Kind {
	case core.MediaMarkerImageUrl, core.MediaMarkerTelegramImageFileId:
		return &TelegramMediaRequest{
			MethodName:      "sendPhoto",
			MediaType:       "photo",
			Value:           marker.Value,
			SupportsCaption: true,
		}
	case core.MediaMarkerVideoUrl, core.MediaMarkerTelegramVideoFileId:
		return &TelegramMediaRequest{
			MethodName:      "sendVideo",
			MediaType:       "video",
			Value:           marker.Value,
			SupportsCaption: true,
		}
	case core.MediaMarkerAudioUrl, core.MediaMarkerTelegramAudioFileId:
		return &TelegramMediaRequest{
			MethodName:      "sendAudio",
			MediaType:       "audio",
			Value:           marker.Value,
			SupportsCaption: true,
		}
	case core.MediaMarkerDocumentUrl, core.MediaMarkerFileUrl, core.MediaMarkerTelegramDocumentFileId:
		return &TelegramMediaRequest{
			MethodName:      "sendDocument",
			MediaType:       "document",
			Value:           marker.Value,
			SupportsCaption: true,
		}
	case core.MediaMarkerStickerUrl, core.MediaMarkerTelegramStickerFileId:
		return &TelegramMediaRequest{
			MethodName:      "sendSticker",
			MediaType:       "sticker",
			Value:           marker.Value,
			SupportsCaption: false,
		}
	default:
		return nil
	}
}

func (r *TelegramMediaRequest) Apply(payload *TelegramMediaPayload) {
	switch r.MediaType {
	case "photo":
		payload.Photo = r.Value
	case "video":
		payload.Video = r.Value
	case "audio":
		payload.Audio = r.Value
	case "document":
		payload.Document = r.Value
	case "sticker":
		payload.Sticker = r.Value
	}
}
