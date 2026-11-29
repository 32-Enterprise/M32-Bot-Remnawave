package main

import (
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/antilopay"
	"github.com/32-Enterprise/worker/pay/aurapay"
	"github.com/32-Enterprise/worker/pay/cispay"
	"github.com/32-Enterprise/worker/pay/cloudpayments"
	"github.com/32-Enterprise/worker/pay/cryptobot"
	"github.com/32-Enterprise/worker/pay/cryptomus"
	"github.com/32-Enterprise/worker/pay/donut"
	"github.com/32-Enterprise/worker/pay/etoplatezhi"
	"github.com/32-Enterprise/worker/pay/freekassa"
	"github.com/32-Enterprise/worker/pay/heleket"
	"github.com/32-Enterprise/worker/pay/jupiter"
	"github.com/32-Enterprise/worker/pay/kassaai"
	"github.com/32-Enterprise/worker/pay/lava"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/mulenpay"
	"github.com/32-Enterprise/worker/pay/overpay"
	"github.com/32-Enterprise/worker/pay/paritypay"
	"github.com/32-Enterprise/worker/pay/paypalych"
	"github.com/32-Enterprise/worker/pay/paypear"
	"github.com/32-Enterprise/worker/pay/platega"
	"github.com/32-Enterprise/worker/pay/riopay"
	"github.com/32-Enterprise/worker/pay/robokassa"
	"github.com/32-Enterprise/worker/pay/rollypay"
	"github.com/32-Enterprise/worker/pay/severpay"
	"github.com/32-Enterprise/worker/pay/stars"
	"github.com/32-Enterprise/worker/pay/stripe"
	"github.com/32-Enterprise/worker/pay/tabpay"
	"github.com/32-Enterprise/worker/pay/tbank"
	"github.com/32-Enterprise/worker/pay/tribute"
	"github.com/32-Enterprise/worker/pay/wata"
	"github.com/32-Enterprise/worker/pay/yookassa"
	"github.com/32-Enterprise/worker/pay/yoomoney"
	"github.com/32-Enterprise/worker/settings"
)

// gateways это все кассы. Новая касса добавляется сюда одной строкой. t даёт кассам адрес возврата в бота
// и возврат звёзд через Telegram.
func gateways(cfg *settings.Settings, t *telegram, publicURL string) []pay.Gateway {
	kassa := yookassa.New(cfg, "", nil)
	kassa.RestrictIPs(yookassa.OfficialNets()) // уведомления ЮKassa только с её адресов
	kassa.Return = t.paidURL
	pl := platega.New(cfg, "", nil)
	pl.Return = t.paidURL
	st := stars.New(cfg)
	st.Refunder = t.client.RefundStarPayment
	hel := heleket.New(cfg, "", nil)
	hel.Return, hel.Hook = t.paidURL, publicURL+"/pay/heleket"
	cm := cryptomus.New(cfg, "", nil)
	cm.Return, cm.Hook = t.paidURL, publicURL+"/pay/cryptomus"
	ym := yoomoney.New(cfg, "", nil)
	ym.Return = t.paidURL
	fk := freekassa.New(cfg, "", nil)
	fk.RestrictIPs(freekassa.OfficialNets()) // уведомления FreeKassa только с её адресов
	wt := wata.New(cfg, "", nil)
	wt.Return = t.paidURL
	lv := lava.New(cfg, "", nil)
	lv.Return, lv.Hook = t.paidURL, publicURL+"/pay/lava"
	cp := cloudpayments.New(cfg, "", nil)
	cp.Return = t.paidURL
	pp := paypalych.New(cfg, "", nil)
	pp.Return = t.paidURL
	mp := mulenpay.New(cfg, "", nil)
	mp.Return = t.paidURL
	ap := antilopay.New(cfg, "", nil)
	ap.Return = t.paidURL
	sv := severpay.New(cfg, "", nil)
	sv.Return = t.paidURL
	rp := rollypay.New(cfg, "", nil)
	rp.Return = t.paidURL
	ar := aurapay.New(cfg, "", nil)
	ar.Return, ar.Hook = t.paidURL, publicURL+"/pay/aurapay"
	cs := cispay.New(cfg, "", nil)
	cs.Return = t.paidURL
	ka := kassaai.New(cfg, "", nil)
	ka.RestrictIPs(freekassa.OfficialNets()) // Kassa AI из семейства FreeKassa: уведомления с тех же адресов
	ka.Return, ka.Hook = t.paidURL, publicURL+"/pay/kassaai"
	ri := riopay.New(cfg, "", nil)
	ri.Return = t.paidURL
	pr := paypear.New(cfg, "", nil)
	pr.Return, pr.Hook = t.paidURL, publicURL+"/pay/paypear"
	ov := overpay.New(cfg, "", nil)
	ov.Return = t.paidURL
	ep := etoplatezhi.New(cfg, "", nil)
	ep.Return, ep.Hook = t.paidURL, publicURL+"/pay/etoplatezhi"
	ju := jupiter.New(cfg, "", nil)
	ju.Hook = publicURL + "/pay/jupiter"
	tb := tabpay.New(cfg, "", nil)
	tb.Return = t.paidURL
	py := paritypay.New(cfg, "", nil)
	py.Return, py.Hook = t.paidURL, publicURL+"/pay/paritypay"
	dn := donut.New(cfg, "", nil)
	dn.Return, dn.Hook = t.paidURL, publicURL+"/pay/donut"
	tk := tbank.New(cfg, "", nil)
	tk.Return, tk.Hook = t.paidURL, publicURL+"/pay/tbank"
	sr := stripe.New(cfg, "", nil)
	sr.Return = t.paidURL
	return []pay.Gateway{
		manual.New(cfg),
		st,
		kassa,
		cryptobot.New(cfg, "", nil),
		pl,
		hel,
		cm,
		ym,
		fk,
		wt,
		robokassa.New(cfg, "", nil),
		lv,
		cp,
		pp,
		tribute.New(cfg), // поиск платежа по донату ставит build: ему нужно ядро
		mp,
		ap,
		sv,
		rp,
		ar,
		cs,
		ka,
		ri,
		pr,
		ov,
		ep,
		ju,
		tb,
		py,
		dn,
		tk,
		sr,
	}
}
