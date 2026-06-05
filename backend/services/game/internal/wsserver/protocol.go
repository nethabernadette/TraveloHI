// Package wsserver implements a native WebSocket transport for the game
// service. Wire protocol is JSON — see docs/websocket-migration.md.
//
// Client → Server frames:
//
//	{ "kind": "input",   "moveX": -1, "moveY": 0, "attack": false, "attackKind": "low_kick"|"front_kick"|"" }
//	{ "kind": "forfeit" }
//
// Server → Client frames:
//
//	{ "kind": "waiting", "state": "waiting_for_opponent" | "waiting_for_room" }
//	{ "kind": "matchFound", "matchId": "<uuid>", "youAreP1": true, "you": {...}, "opponent": {...} }
//	{ "kind": "state",  "frame": <tick>, "remainingMs": <ms>, "you": {...}, "opponent": {...}, "phase": "IN_PROGRESS" }
//	{ "kind": "over",   "winnerUserId": "<uuid|>", "draw": false, "prizeAmount": 50 }
//	{ "kind": "error",  "message": "rate_limited" }
package wsserver

// ClientFrame is the discriminated union of inbound frames. AttackKind is
// optional and only meaningful when Attack is true:
//   - "low_kick"   : s+space (15 damage)
//   - "front_kick" : a/d+space (10 damage)
//   - ""           : legacy single-attack — treated as front kick by the
//                    arena so older clients keep working.
type ClientFrame struct {
	Kind       string `json:"kind"`
	MoveX      int32  `json:"moveX,omitempty"`
	MoveY      int32  `json:"moveY,omitempty"`
	Attack     bool   `json:"attack,omitempty"`
	AttackKind string `json:"attackKind,omitempty"`
}

// PlayerSnapshot is the per-player block embedded in matchFound / state frames.
// ActionState mirrors the arena FSM strings so the client renderer can pick
// the right animation: "idle" | "walking" | "jumping" | "low_kick" |
// "front_kick" | "hitstun". OnGround lets the client distinguish a hop-in-
// progress from a grounded idle.
type PlayerSnapshot struct {
	UserID      string  `json:"userId"`
	DisplayName string  `json:"displayName"`
	X           float32 `json:"x"`
	Y           float32 `json:"y"`
	HP          int32   `json:"hp"`
	Facing      int32   `json:"facing"`
	Attacking   bool    `json:"attacking"`
	ActionState string  `json:"actionState,omitempty"`
	AttackKind  string  `json:"attackKind,omitempty"`
	OnGround    bool    `json:"onGround"`
}

// ServerFrame is the discriminated union of outbound frames.
type ServerFrame struct {
	Kind         string          `json:"kind"`
	State        string          `json:"state,omitempty"`
	MatchID      string          `json:"matchId,omitempty"`
	YouAreP1     bool            `json:"youAreP1,omitempty"`
	You          *PlayerSnapshot `json:"you,omitempty"`
	Opponent     *PlayerSnapshot `json:"opponent,omitempty"`
	Frame        int64           `json:"frame,omitempty"`
	RemainingMs  int64           `json:"remainingMs,omitempty"`
	Phase        string          `json:"phase,omitempty"`
	WinnerUserID string          `json:"winnerUserId,omitempty"`
	Draw         bool            `json:"draw,omitempty"`
	PrizeAmount  int64           `json:"prizeAmount,omitempty"`
	Message      string          `json:"message,omitempty"`
}
