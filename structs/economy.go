package structs

type EconomyUser struct {
	ID        string `rethinkdb:"id"`
	COIN      int64
	BANK      int64
	LAST_WORK int64 `rethinkdb:"LAST_WORK,omitempty"`
	// ITEMS to ekwipunek ze sklepu: id przedmiotu -> liczba sztuk.
	// Pole opcjonalne — stare rekordy bez niego działają jak pusty ekwipunek.
	ITEMS map[string]int64 `rethinkdb:"ITEMS,omitempty"`
}
type EconomyUserUpdate struct {
	COIN int64
	BANK int64
}
