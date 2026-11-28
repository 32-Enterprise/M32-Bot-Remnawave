package core

import "strconv"

// checkGraceSquads не даёт включить мягкий доступ без сквада и стереть сквад у включённого:
// абонент остался бы без серверов.
func (c *Core) checkGraceSquads(p settingPayload) error {
	switch p.Key {
	case "grace.enabled":
		on, _ := strconv.ParseBool(p.Value)
		if !p.Reset && on && len(splitList(c.cfg.String("grace.squads"))) == 0 {
			return ErrGraceNoSquad
		}
	case "grace.squads":
		if c.cfg.Bool("grace.enabled") && (p.Reset || len(splitList(p.Value)) == 0) {
			return ErrGraceNoSquad
		}
	}
	return nil
}
