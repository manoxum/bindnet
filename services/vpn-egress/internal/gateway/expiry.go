package gateway

import (
	"log"
	"time"
)

const expiryCheck = 10 * time.Minute

// reapExpiredProfiles apaga os perfis importados cuja conta ja expirou (por
// exemplo a conta gratuita do VPN Jantit): sem a conta o perfil so falharia.
func (p *Pool) reapExpiredProfiles() {
	ticker := time.NewTicker(expiryCheck)
	defer ticker.Stop()
	for {
		p.removeExpiredProfiles(time.Now())
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Pool) removeExpiredProfiles(now time.Time) []string {
	removed, err := p.profiles.RemoveExpired(now)
	if err != nil {
		log.Printf("[vpn-egress] não foi possível remover perfis expirados: %v", err)
	}
	for _, id := range removed {
		log.Printf("[vpn-egress] perfil %s removido: a conta expirou", id)
	}
	return removed
}
