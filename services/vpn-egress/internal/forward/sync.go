package forward

import "context"

// syncRules instala a regra de prohibit ANTES da de lookup e so a apaga
// DEPOIS: em nenhum instante um cliente sem tunel tem saida direta. Clientes
// sem worker (target ausente) ficam so com prohibit.
func (m *Manager) syncRules(ctx context.Context, ips []string, target map[string]int) error {
	var first error
	keep := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	wantedSet := map[string]bool{}
	for _, ip := range ips {
		wantedSet[ip] = true
		old, had := m.applied[ip]
		slot, has := target[ip]
		if !had {
			keep(m.run(ctx, "ip", prohibitRule("add", ip)...))
			m.applied[ip] = -1
			old = -1
		}
		if has && slot != old {
			keep(m.run(ctx, "ip", lookupRule("add", ip, slot)...))
			if old >= 0 {
				_ = m.run(ctx, "ip", lookupRule("del", ip, old)...)
			}
			m.applied[ip] = slot
		}
		if !has && old >= 0 {
			_ = m.run(ctx, "ip", lookupRule("del", ip, old)...)
			m.applied[ip] = -1
		}
	}
	for ip, slot := range m.applied {
		if wantedSet[ip] {
			continue
		}
		if slot >= 0 {
			_ = m.run(ctx, "ip", lookupRule("del", ip, slot)...)
		}
		_ = m.run(ctx, "ip", prohibitRule("del", ip)...)
		delete(m.applied, ip)
	}
	return first
}
