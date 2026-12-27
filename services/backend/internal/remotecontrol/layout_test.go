package remotecontrol

import "testing"

func TestLayoutOver(t *testing.T) {
	stored := Layout{Side: "left", Position: 1, X: -2}
	if got := (Layout{Side: "left", Position: 1}).over(stored); got.X != -2 {
		t.Errorf("um programa antigo não pode perder a célula: %+v", got)
	}
	if got := (Layout{Side: "right", Position: 1}).over(stored); got.placed() {
		t.Errorf("mudar de borda larga a célula: %+v", got)
	}
	if got := (Layout{X: 1, Y: -3}).over(stored); got.Side != "top" || got.Position != 2 {
		t.Errorf("borda derivada da célula: %+v", got)
	}
}

func TestFill(t *testing.T) {
	node := func(id string, layout Layout) Node {
		return Node{ID: id, Grant: Grant{State: StateActive, Layout: layout}}
	}
	nodes := []Node{node("a", Layout{Side: "right"}), node("b", Layout{Side: "right", X: 1}), node("c", Layout{Side: "right", Position: 1}), node("d", Layout{})}
	fill(pointers(nodes, func(n *Node) *Node { return n }))
	for i, x := range []int{2, 1, 3, 0} {
		if nodes[i].X != x || nodes[i].Y != 0 {
			t.Errorf("%s ficou em (%d,%d), devia ficar em x=%d", nodes[i].ID, nodes[i].X, nodes[i].Y, x)
		}
	}
}
