package settings

import "strings"

// Choice это вариант настройки-выбора: значение в базе и подпись в админке.
type Choice struct {
	Value string
	Label string
}

// Режим бонуса за друга ref.reward: деньги на баланс (умолчание) или дни подписки. Денежные ключи приглашений
// действуют только в режиме «деньги».
const (
	refMoneyValue = "money"
	refMoney      = "ref.reward=" + refMoneyValue
)

var refRewards = []Choice{{refMoneyValue, "Деньги на баланс"}, {"days", "Дни подписки"}}

// hasChoice говорит, что значение есть среди вариантов настройки-выбора.
func (d Def) hasChoice(v string) bool {
	for _, c := range d.Choices {
		if c.Value == v {
			return true
		}
	}
	return false
}

// checkChoice отказывает значению не из вариантов. Подсказка собирается из вариантов реестра, значения в ней нет.
func checkChoice(def Def, norm string) error {
	if len(def.Choices) == 0 || def.hasChoice(norm) {
		return nil
	}
	vals := make([]string, len(def.Choices))
	for i, c := range def.Choices {
		vals[i] = c.Value
	}
	return &BadValue{Key: def.Key, Kind: def.Kind, Hint: "одно из: " + strings.Join(vals, ", ")}
}
