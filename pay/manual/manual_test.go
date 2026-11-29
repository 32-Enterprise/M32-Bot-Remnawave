package manual

import (
	"testing"

	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

func TestManualSuite(t *testing.T) {
	cfg := coretest.NewConfig(t)
	if err := cfg.Set("manual.details", "Карта 0000, в комментарии ваш номер"); err != nil {
		t.Fatal(err)
	}
	gatewaytest.Run(t, gatewaytest.Case{
		Gateway:      New(cfg),
		Unconfigured: New(coretest.NewConfig(t)),
		Amount:       30000,
	})
}

func FuzzVerify(f *testing.F) {
	gatewaytest.FuzzVerify(f, func(t *testing.T) gatewaytest.Verifier {
		cfg := coretest.NewConfig(t)
		if err := cfg.Set("manual.details", "Карта 0000, в комментарии ваш номер"); err != nil {
			t.Fatal(err)
		}
		return New(cfg)
	})
}
