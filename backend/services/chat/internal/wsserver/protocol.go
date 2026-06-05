

package wsserver


type ClientFrame struct {
	Kind           string `json:"kind"`
	ConversationID string `json:"conversationId,omitempty"`
	Body           string `json:"body,omitempty"`
	On             bool   `json:"on,omitempty"`
	UpToMessageID  string `json:"upToMessageId,omitempty"`
	
	
	ClientMsgID string `json:"clientMsgId,omitempty"`
}


type ServerFrame struct {
	Kind           string `json:"kind"`
	ConversationID string `json:"conversationId,omitempty"`
	ID             string `json:"id,omitempty"`
	SenderUserID   string `json:"senderUserId,omitempty"`
	SenderRole     string `json:"senderRole,omitempty"`


	ReceiverUserID string `json:"receiverUserId,omitempty"`
	Body           string `json:"body,omitempty"`
	CreatedAt      int64  `json:"createdAt,omitempty"`
	SeenAt         int64  `json:"seenAt,omitempty"`
	
	
	ClientMsgID    string `json:"clientMsgId,omitempty"`
	On             bool   `json:"on,omitempty"`
	UpToMessageID  string `json:"upToMessageId,omitempty"`
	At             int64  `json:"at,omitempty"`
	Message        string `json:"message,omitempty"` 
}
