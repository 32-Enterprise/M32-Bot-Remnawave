package core

// TrialShown отдаёт лимиты пробного так, как их видит абонент: трафик в байтах (0 значит без лимита) и устройства.
// При trial.traffic_hidden абонент видит трафик без лимита, а в панели стоит trial.traffic_gb: от злоупотреблений.
func (c *Core) TrialShown() (trafficBytes int64, devices int) {
	devices = int(c.cfg.Int("trial.devices"))
	if c.cfg.Bool("trial.traffic_hidden") {
		return 0, devices
	}
	return c.cfg.Int("trial.traffic_gb") * gib, devices
}
