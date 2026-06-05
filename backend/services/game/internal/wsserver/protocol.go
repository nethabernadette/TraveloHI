

package wsserver


type ClientFrame struct {
	Kind       string `json:"kind"`
	MoveX      int32  `json:"moveX,omitempty"`
	MoveY      int32  `json:"moveY,omitempty"`
	Attack     bool   `json:"attack,omitempty"`
	AttackKind string `json:"attackKind,omitempty"`
}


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
