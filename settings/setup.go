package settings

// ScreenSetup это экран «Первая настройка» админки.
const ScreenSetup = "setup"

// Первая настройка: скрыта ли она и когда последний раз прошла проверка бота. Их меняет только ядро: кнопка «Скрыть
// настройку», проверка бота и самоскрытие, когда сделаны все шаги. Общим путём настроек они не правятся,
// в «Настройках» их нет.
func init() {
	registry = append(registry,
		Def{Key: "setup.done", Kind: KindBool, Default: "false", Group: "system", Screen: ScreenSetup,
			Desc: "Первая настройка скрыта: владелец нажал «Скрыть настройку» или прошёл все пять шагов. Ставится только на её экране"},
		Def{Key: "setup.checked_at", Kind: KindInt, Default: "0", Group: "system", Screen: ScreenSetup,
			Desc: "Когда прошла последняя проверка бота на экране «Первая настройка», секунды Unix. 0: последняя проверка не прошла или её не было"},
	)
}
