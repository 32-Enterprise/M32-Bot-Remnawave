package pay

import "github.com/32-Enterprise/worker/core"

// Recurrer это касса с автоплатежом: Gateway и сохранение способа оплаты, списание по нему и отзыв.
// Интерфейс необязательный: касса, которая его не реализует, просто не предлагает автоплатёж.
// Общий набор тестов лежит в gatewaytest.RunRecurring.
type Recurrer interface {
	Gateway
	core.Recurrer
}
