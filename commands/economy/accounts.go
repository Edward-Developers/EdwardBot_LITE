package economy

import (
	"EdwardBot_LITE/database"
	"EdwardBot_LITE/structs"
	"errors"

	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// ensureUser zwraca konto ekonomii użytkownika, tworząc je, jeśli nie istnieje.
func ensureUser(userID string) (structs.EconomyUser, error) {
	user, err := getUser(userID)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, r.ErrEmptyResult) {
		return structs.EconomyUser{}, err
	}

	user = structs.EconomyUser{ID: userID}
	if err := r.Table("Economies").Insert(user).Exec(database.Session); err != nil {
		// Konto mogło powstać równolegle w innej komendzie — próbujemy odczytu.
		return getUser(userID)
	}
	return user, nil
}

func getUser(userID string) (structs.EconomyUser, error) {
	cursor, err := r.Table("Economies").Get(userID).Run(database.Session)
	if err != nil {
		return structs.EconomyUser{}, err
	}
	defer cursor.Close()

	var user structs.EconomyUser
	if err := cursor.One(&user); err != nil {
		return structs.EconomyUser{}, err
	}
	return user, nil
}

// itemsTerm to wyrażenie ReQL na ekwipunek wiersza, bezpieczne dla
// starych rekordów bez pola ITEMS.
func itemsTerm(row r.Term) r.Term {
	return row.Field("ITEMS").Default(r.Expr(map[string]interface{}{}))
}

// itemCountTerm to wyrażenie ReQL na liczbę sztuk przedmiotu w wierszu.
func itemCountTerm(row r.Term, itemID string) r.Term {
	return itemsTerm(row).Field(itemID).Default(0)
}

// atomicDebit odejmuje amount monet tylko, gdy saldo wystarcza — warunek
// jest sprawdzany po stronie bazy, więc równoległe wydatki nie zejdą
// poniżej zera. Zwraca false przy braku środków.
func atomicDebit(userID string, amount int64) (bool, error) {
	res, err := r.Table("Economies").
		Filter(func(row r.Term) r.Term {
			return row.Field("id").Eq(userID).
				And(row.Field("COIN").Default(0).Ge(amount))
		}).
		Update(map[string]interface{}{
			"COIN": r.Row.Field("COIN").Default(0).Sub(amount),
		}).
		RunWrite(database.Session)
	if err != nil {
		return false, err
	}
	return res.Replaced > 0, nil
}

// credit dopisuje amount monet do konta (konto musi istnieć).
func credit(userID string, amount int64) error {
	return r.Table("Economies").Get(userID).Update(map[string]interface{}{
		"COIN": r.Row.Field("COIN").Default(0).Add(amount),
	}).Exec(database.Session)
}
