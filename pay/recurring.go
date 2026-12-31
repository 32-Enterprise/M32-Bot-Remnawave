package pay

import "github.com/32-Enterprise/worker/core"

// Recurrer это касса с автоплатежом: Gateway и сохранение способа оплаты, списание по нему и отзыв.
// Интерфейс необязательный: касса, которая его не реализует, просто не предлагает автоплатёж.
// Общий набор тестов лежит в gatewaytest.RunRecurring.
type Recurrer interface {
	Gateway
	core.Recurrer
}

// Subscriber это касса, которая сама ведёт подписку и списывает раз в период (Platega). Ядро оформляет подписку
// и отменяет её, а о каждом списании узнаёт из вебхука. Общий набор тестов лежит в gatewaytest.RunSubscriber.
type Subscriber interface {
	Gateway
	core.Subscriber
}
