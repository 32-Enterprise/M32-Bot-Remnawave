package settings

// hintText это текст подсказки к отказу своей проверки. Тип не экспортирован: снаружи пакета Bad принимает только
// строковую константу, поэтому значение настройки (оно может быть секретом) в подсказку попасть не может.
type hintText string

// Hint это отказ своей проверки настройки: подсказка админу, написанная заранее.
type Hint struct{ text hintText }

// Bad это отказ проверки с подсказкой. Подсказка только константой: значение в неё не попадёт.
func Bad(text hintText) *Hint { return &Hint{text: text} }

// String отдаёт подсказку.
func (h *Hint) String() string { return string(h.text) }

// Check это своя проверка значения настройки: nil значит «подходит», иначе подсказка админу.
type Check func(value string) *Hint

// checks это свои проверки значений по ключу. Их добавляют пакеты, которые знают правила, например
// список приложений для подключения. Тип значения реестр проверяет сам.
var checks = map[string]Check{}

// SetCheck добавляет проверку значения настройки. Зовётся только при старте программы, до чтения настроек.
func SetCheck(key string, fn Check) { checks[key] = fn }

// BadValue это отказ значения настройки: не подходит к типу (Kind) или не прошло свою проверку (Hint).
// Ни значения, ни чужого текста в нём нет: только ключ, тип и подсказка константой. errors.Is(err, ErrBadValue).
type BadValue struct {
	Key  string
	Kind Kind   // тип, к которому значение не подошло; при отказе своей проверки не важен
	Hint string // подсказка своей проверки; пусто: значение не подошло к типу
}

func (e *BadValue) Error() string {
	if e.Hint != "" {
		return e.Key + ": " + ErrBadValue.Error() + ": " + e.Hint
	}
	return e.Key + ": " + ErrBadValue.Error() + ": нужен тип " + e.Kind.String()
}

func (e *BadValue) Unwrap() error { return ErrBadValue }

// check проверяет нормализованное значение своей проверкой ключа.
func check(def Def, norm string) error {
	if err := checkChoice(def, norm); err != nil {
		return err
	}
	fn := checks[def.Key]
	if fn == nil {
		return nil
	}
	if h := fn(norm); h != nil {
		return &BadValue{Key: def.Key, Kind: def.Kind, Hint: string(h.text)}
	}
	return nil
}

// keyed дописывает ключ в отказ по типу.
func keyed(key string, err error) error {
	if b, ok := err.(*BadValue); ok {
		b.Key = key
	}
	return err
}
