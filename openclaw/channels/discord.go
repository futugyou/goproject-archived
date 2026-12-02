package channels

import "encoding/json"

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
