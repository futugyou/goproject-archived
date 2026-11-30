package channels

import (
	"time"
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
