// Package wsserver implements a native WebSocket transport for the chat
// service. The wire protocol is JSON — see docs/websocket-migration.md.
//
// Client → Server frames:
//
//	{ "kind": "hello",  "conversationId": "<uuid>" }   // user: leave empty; admin: per-conv
//	{ "kind": "hello",  "conversationId": "" }         // admin lobby — read-only global feed
//	{ "kind": "msg",    "body": "..." }
//	{ "kind": "typing", "on": true|false }
//	{ "kind": "seen",   "upToMessageId": "<uuid>" }
//
// Server → Client frames (every frame carries conversationId so the client
// can filter, especially admin lobby subscribers who multiplex many convs):
//
//	{ "kind": "msg",    "conversationId": "<uuid>", "id": "...", "senderUserId": "...", "senderRole": "user|admin", "body": "...", "createdAt": <unix>, "seenAt": <unix> }
//	{ "kind": "typing", "conversationId": "<uuid>", "senderUserId": "...", "senderRole": "user|admin", "on": true|false }
//	{ "kind": "seen",   "conversationId": "<uuid>", "senderUserId": "...", "at": <unix> }
//	{ "kind": "error",  "message": "..." }
package wsserver

// ClientFrame is the discriminated union of all inbound frames. The unused
// fields are ignored at decode time per the `omitempty` tags. We deliberately
// keep this loose so adding a new kind doesn't break older clients.
type ClientFrame struct {
	Kind           string `json:"kind"`
	ConversationID string `json:"conversationId,omitempty"`
	Body           string `json:"body,omitempty"`
	On             bool   `json:"on,omitempty"`
	UpToMessageID  string `json:"upToMessageId,omitempty"`
	// ClientMsgID is set by the sender on outbound `msg` frames so it can
	// reconcile the server echo against an optimistic local insert.
	ClientMsgID string `json:"clientMsgId,omitempty"`
}

// ServerFrame is the discriminated union of all outbound frames. Every frame
// (except plain errors) carries `conversationId` so the client can route it
// to the correct chat window — critical for the admin lobby subscriber,
// which sees frames from many conversations on the same socket.
type ServerFrame struct {
	Kind           string `json:"kind"`
	ConversationID string `json:"conversationId,omitempty"`
	ID             string `json:"id,omitempty"`
	SenderUserID   string `json:"senderUserId,omitempty"`
	SenderRole     string `json:"senderRole,omitempty"`
	// ReceiverUserID identifies the audience: empty when the message is
	// from user→admin (any admin reading is a valid receiver), otherwise
	// the conversation's user_id.
	ReceiverUserID string `json:"receiverUserId,omitempty"`
	Body           string `json:"body,omitempty"`
	CreatedAt      int64  `json:"createdAt,omitempty"`
	SeenAt         int64  `json:"seenAt,omitempty"`
	// ClientMsgID is echoed back on `msg` frames so the originator can
	// reconcile its optimistic insert with the server's authoritative row.
	ClientMsgID    string `json:"clientMsgId,omitempty"`
	On             bool   `json:"on,omitempty"`
	UpToMessageID  string `json:"upToMessageId,omitempty"`
	At             int64  `json:"at,omitempty"`
	Message        string `json:"message,omitempty"` // for kind=error
}
