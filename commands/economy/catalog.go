package economy

import (
	"fmt"
	"strings"
)

// Katalog sklepu — ceny i bonusy edytuj tutaj, reszta ekonomii
// korzysta z tych wartości. Ceny dobrane względem .work (10–69 monet
// co godzinę, średnio ok. 40): kawa zwraca się przy dobrej wypłacie,
// laptop po ok. 100 pracach, mikrofon to cel prestiżowy.
const (
	// CoffeeBonusPercent to jednorazowy bonus kawy liczony od bazowej
	// wypłaty .work (200% = wypłata bazowa + 200% bonusu).
	CoffeeBonusPercent = 200
	// LaptopBonusPercent to stały bonus laptopa do każdej wypłaty .work.
	LaptopBonusPercent = 25
)

// ShopItem opisuje jeden przedmiot ze sklepu.
type ShopItem struct {
	ID      string
	Name    string
	Emoji   string
	Price   int64
	Aliases []string
	// Unique oznacza przedmiot kupowany tylko raz (stały).
	Unique bool
	// Consumable oznacza przedmiot zużywany przy .work (może się stackować).
	Consumable bool
}

// ShopCatalog to lista przedmiotów dostępnych w .shop.
var ShopCatalog = []ShopItem{
	{
		ID:         "kawa",
		Name:       "Kawa",
		Emoji:      "☕",
		Price:      100,
		Aliases:    []string{"coffee"},
		Consumable: true,
	},
	{
		ID:      "laptop",
		Name:    "Laptop",
		Emoji:   "💻",
		Price:   1000,
		Aliases: []string{"komputer"},
		Unique:  true,
	},
	{
		ID:      "mikrofon",
		Name:    "Złoty mikrofon",
		Emoji:   "🎤",
		Price:   5000,
		Aliases: []string{"złoty mikrofon", "zloty mikrofon", "mic"},
		Unique:  true,
	},
}

// Effect zwraca opis działania przedmiotu pokazywany w .shop.
func (item ShopItem) Effect() string {
	switch item.ID {
	case "kawa":
		return fmt.Sprintf("Jednorazowy bonus +%d%% bazowej wypłaty przy następnym .work (zużywana automatycznie, może się stackować).", CoffeeBonusPercent)
	case "laptop":
		return fmt.Sprintf("Stały bonus +%d%% bazowej wypłaty do każdego .work. Kupowany raz.", LaptopBonusPercent)
	case "mikrofon":
		return "Przedmiot prestiżowy — znaczek 🎤 przy Twojej nazwie w .top. Kupowany raz."
	default:
		return ""
	}
}

// FindItem szuka przedmiotu po id, nazwie albo aliasie (bez wielkości liter).
func FindItem(query string) (ShopItem, bool) {
	normalized := normalizeItemQuery(query)
	for _, item := range ShopCatalog {
		if normalized == normalizeItemQuery(item.ID) || normalized == normalizeItemQuery(item.Name) {
			return item, true
		}
		for _, alias := range item.Aliases {
			if normalized == normalizeItemQuery(alias) {
				return item, true
			}
		}
	}
	return ShopItem{}, false
}

func normalizeItemQuery(query string) string {
	query = strings.ToLower(strings.TrimSpace(query))
	query = strings.ReplaceAll(query, "-", " ")
	query = strings.ReplaceAll(query, "_", " ")
	return strings.Join(strings.Fields(query), " ")
}

// ItemCount zwraca liczbę sztuk przedmiotu w ekwipunku (0 dla starych rekordów).
func ItemCount(userItems map[string]int64, itemID string) int64 {
	if userItems == nil {
		return 0
	}
	return userItems[itemID]
}

// CalculateWorkReward liczy wypłatę .work z bonusami. Bonusy są liczone
// od wypłaty bazowej i dodawane do siebie: total = baza + laptop + kawa.
// Bonus laptopa zaokrąglany jest w dół, ale przy dodatniej bazie wynosi
// co najmniej 1 monetę.
func CalculateWorkReward(base int64, userItems map[string]int64) (total, laptopBonus, coffeeBonus int64, coffeeUsed bool) {
	if ItemCount(userItems, "laptop") > 0 {
		laptopBonus = base * LaptopBonusPercent / 100
		if laptopBonus == 0 && base > 0 {
			laptopBonus = 1
		}
	}
	if ItemCount(userItems, "kawa") > 0 {
		coffeeBonus = base * CoffeeBonusPercent / 100
		coffeeUsed = true
	}
	total = base + laptopBonus + coffeeBonus
	return total, laptopBonus, coffeeBonus, coffeeUsed
}
