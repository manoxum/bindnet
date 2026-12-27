package remotecontrol

import (
	"cmp"
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"bindnet/backend/internal/pairing"
)

// maxCell limita a grelha a volta deste computador.
const maxCell = 100

// Limites da velocidade do ponteiro, em percentagem.
const minSpeed, maxSpeed = 25, 400

// Layout e o que quem controla muda quando quiser, sem perguntar ao outro.
// X e Y sao a celula do no na grelha, com este computador em (0,0); (0,0) no no
// quer dizer «sem celula». Side e Position derivam dela (e servem os programas
// que ainda so conhecem a borda).
type Layout struct {
	Enabled   bool   `json:"enabled"`
	Side      string `json:"side"`
	Position  int    `json:"position"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Clipboard bool   `json:"clipboard"`
	// Screens poe cada ecra do no na sua celula (nome do monitor); vazio = juntos
	// em X,Y. Ausente num pedido = fica como esta.
	Screens   Screens `json:"screens,omitempty"`
	ADBSerial string  `json:"adbSerial"`
	// PointerSpeed: percentagem aplicada ao movimento; 0 = automática (ver o agente).
	PointerSpeed int `json:"pointerSpeed"`
}

var serialPattern = regexp.MustCompile(`^[A-Za-z0-9._:\-]{0,128}$`)

var steps = map[string][2]int{"left": {-1, 0}, "right": {1, 0}, "top": {0, -1}, "bottom": {0, 1}}

func abs(v int) int { return max(v, -v) }

func (l Layout) validate() error {
	switch {
	case l.Side != "" && steps[l.Side] == [2]int{}:
		return errors.New("borda inválida")
	case l.Position < 0 || l.Position > maxCell || abs(l.X) > maxCell || abs(l.Y) > maxCell:
		return errors.New("posição inválida")
	case !l.Screens.valid():
		return errors.New("disposição dos ecrãs inválida")
	case l.PointerSpeed != 0 && (l.PointerSpeed < minSpeed || l.PointerSpeed > maxSpeed):
		return errors.New("velocidade do ponteiro inválida")
	// Vai para a linha de comandos do adb: nunca pode parecer uma opcao.
	case !serialPattern.MatchString(l.ADBSerial) || strings.HasPrefix(l.ADBSerial, "-"):
		return errors.New("dispositivo adb inválido")
	}
	return nil
}

func (l Layout) placed() bool { return l.X != 0 || l.Y != 0 }

// over junta o pedido ao que esta gravado. Quem nao manda celula e nao muda de
// borda mantem a que tinha.
func (l Layout) over(stored Layout) Layout {
	if !l.placed() {
		if l.Side == stored.Side && l.Position == stored.Position {
			l.X, l.Y = stored.X, stored.Y
		}
		return l
	}
	switch {
	case abs(l.X) >= abs(l.Y) && l.X < 0:
		l.Side = "left"
	case abs(l.X) >= abs(l.Y):
		l.Side = "right"
	case l.Y < 0:
		l.Side = "top"
	default:
		l.Side = "bottom"
	}
	l.Position = max(abs(l.X), abs(l.Y)) - 1
	return l
}

func pointers[T any](list []T, node func(*T) *Node) []*Node {
	out := make([]*Node, len(list))
	for i := range list {
		out[i] = node(&list[i])
	}
	return out
}

// fill da uma celula livre, em fila a partir da borda, a quem so tem borda.
func fill(nodes []*Node) {
	taken, loose := map[[2]int]bool{}, []*Node{}
	for _, n := range nodes {
		switch {
		case n.State != StateActive:
		case n.placed():
			taken[[2]int{n.X, n.Y}] = true
		case steps[n.Side] != [2]int{}:
			loose = append(loose, n)
		}
	}
	slices.SortFunc(loose, func(a, b *Node) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	for _, n := range loose {
		step := steps[n.Side]
		for k := 1; k <= maxCell; k++ {
			if cell := [2]int{step[0] * k, step[1] * k}; !taken[cell] {
				taken[cell], n.X, n.Y = true, cell[0], cell[1]
				break
			}
		}
	}
}

// SetLayout liga, desliga e posiciona: decide so quem controla.
func (s *Service) SetLayout(ctx context.Context, id string, layout Layout) (Node, error) {
	if err := layout.validate(); err != nil {
		return Node{}, err
	}
	return s.update(ctx, id, func(p pairing.Pairing, g *Grant) error {
		if layout.Enabled && (newNode(p, *g, time.Now()).State != StateActive || g.Mode == ModeReceive) {
			return errors.New("não há emparelhamento de controle válido para controlar este nó")
		}
		if layout.Screens == nil {
			layout.Screens = g.Screens
		}
		g.Layout = layout.over(g.Layout)
		return nil
	})
}
