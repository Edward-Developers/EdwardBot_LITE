package structs

type EconomyUser struct {
	ID        string `rethinkdb:"id"`
	COIN      int64
	BANK      int64
	LAST_WORK int64 `rethinkdb:"LAST_WORK,omitempty"`
}
type EconomyUserUpdate struct {
	COIN int64
	BANK int64
}
