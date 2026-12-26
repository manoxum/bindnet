//go:build !notray

package tray

import (
	"fyne.io/systray"

	"bindnet/desktop/internal/bindnet"
)

// maxNodes limita o submenu; a janela mostra todos.
const maxNodes = 8

type controlMenu struct {
	root  *systray.MenuItem
	nodes []nodeMenu
	// current acompanha as entradas, para o clique saber de que nó é; protegido por Tray.mu.
	current []bindnet.ControlNode
}

type nodeMenu struct{ item, screen, enabled *systray.MenuItem }

func (t *Tray) buildControl() {
	t.control.root = systray.AddMenuItem("Controle remoto", "")
	t.control.current = make([]bindnet.ControlNode, maxNodes)
	for i := range maxNodes {
		item := t.control.root.AddSubMenuItem("", "")
		node := nodeMenu{item: item,
			screen:  on(item.AddSubMenuItem("Ver ecrã", ""), func() { t.Screen(t.node(i).ID) }),
			enabled: on(item.AddSubMenuItemCheckbox("Controle ligado", "", false), func() { t.Toggle(t.node(i)) })}
		item.Hide()
		t.control.nodes = append(t.control.nodes, node)
	}
	on(t.control.root.AddSubMenuItem("Ecrãs, canais e pedidos…", ""), func() { t.Show("control") })
}

func (t *Tray) node(i int) bindnet.ControlNode {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.control.current[i]
}

// updateControl mostra os nós que este computador pode controlar.
func (t *Tray) updateControl(ready bool, nodes []bindnet.ControlNode) {
	mine := controllable(nodes)
	visible(t.control.root, ready && len(nodes) > 0)
	for i, menu := range t.control.nodes {
		visible(menu.item, i < len(mine))
		if i >= len(mine) {
			continue
		}
		t.mu.Lock()
		t.control.current[i] = mine[i]
		t.mu.Unlock()
		menu.item.SetTitle(mine[i].Name)
		visible(menu.screen, mine[i].Screen)
		if mine[i].Enabled {
			menu.enabled.Check()
		} else {
			menu.enabled.Uncheck()
		}
	}
}
