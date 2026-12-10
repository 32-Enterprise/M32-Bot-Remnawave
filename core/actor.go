package core

import "context"

// Actor это админ, от имени которого идёт действие: кто, а не что ему разрешено. Поле закрыто, поэтому собрать
// Actor из числа вне ядра нельзя: бот и API получают его только из входов ниже, где личность уже проверена.
// Права и владельца по актуальным данным проверяют asAdmin и readAs на каждый вызов: отключённому помощнику
// с Actor от прежней сессии они всё равно откажут. Нулевой Actor недействителен, ядро ему отказывает.
//
// Входы, где ядро выдаёт Actor:
//   - SessionAdmin: сессия админки, открытая паролем и подтверждением в Telegram;
//   - StaffActor: нажатие кнопки или код в группе от Telegram ID, которого ядро признаёт админом;
//   - GroupActor: сообщение в привязанной группе админов, автора которого подтверждает Telegram;
//   - ConsoleActor: команда на сервере от имени владельца из OWNER_TG_ID;
//   - ReadKeyActor: свой сервис владельца по ключу чтения, который владелец подтвердил «Да»: владелец с номером
//     ключа (key), ему открыто только чтение с правами ReadKeyPerms;
//   - внутри ядра автор заявки после «Да» владельца (actorOf из записанной заявки) и сам владелец (ownerActor).
type Actor struct {
	tg  int64
	key int64 // номер ключа чтения; 0 у админа
}

// actorOf собирает Actor. Зовут его только входы ядра и исполнение заявок, которые ядро само записало.
func actorOf(tg int64) Actor { return Actor{tg: tg} }

// valid говорит, что Actor выдан ядром: у нулевого нет Telegram ID.
func (a Actor) valid() bool { return a.tg > 0 }

// ownerActor это владелец из окружения: от его имени ядро применяет то, что он подтвердил кнопкой «Да».
func (c *Core) ownerActor() Actor { return actorOf(c.owner) }

// ConsoleActor это владелец для команд на сервере (`worker import panel` и других): кто запускает их из консоли,
// тот уже владеет сервером и его окружением. Бот и API его не зовут, это держит тест устройства.
func (c *Core) ConsoleActor() Actor { return c.ownerActor() }

// StaffActor выдаёт Actor для кнопки или сообщения в Telegram от tgID, если ядро сейчас признаёт его админом:
// владелец или включённый помощник хоть с одним правом. Иначе ErrForbidden без записи в журнал: посторонний
// в группе не будит владельца тревогой. Бот передаёт сюда только отправителя апдейта.
func (c *Core) StaffActor(ctx context.Context, tgID int64) (Actor, error) {
	if !c.isStaff(ctx, tgID) {
		return Actor{}, ErrForbidden
	}
	return actorOf(tgID), nil
}

// GroupActor выдаёт Actor автору сообщения в привязанной группе админов. Кто есть в группе, решают админы, а автора
// подтверждает Telegram, поэтому Actor выдаётся любому участнику: право проверит сама функция и отказ запишет
// в журнал. Сообщение не из привязанной группы: ErrForbidden, группа не привязана: ErrNotFound.
func (c *Core) GroupActor(ctx context.Context, chatID, tgID int64) (Actor, error) {
	ch, err := c.AdminChat(ctx)
	if err != nil {
		return Actor{}, err
	}
	if ch.ChatID != chatID || tgID <= 0 {
		return Actor{}, ErrForbidden
	}
	return actorOf(tgID), nil
}
