package ws

// ClientMessage represents inbound messages from clients.
type ClientMessage struct {
	Type           string `json:"type"`
	ConversationID *int64 `json:"conversationId,omitempty"`
	Room           string `json:"room,omitempty"`
	Body           string `json:"body,omitempty"`
}

// ServerMessage represents outbound events to clients.
type ServerMessage struct {
	Type           string      `json:"type"`
	ConversationID *int64      `json:"conversationId,omitempty"`
	Room           string      `json:"room,omitempty"`
	Message        interface{} `json:"message,omitempty"`
	SystemMessage  string      `json:"messageText,omitempty"`
}
