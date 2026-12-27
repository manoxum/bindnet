package remotecontrol

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"regexp"
)

// screensKey guarda, em panel_config, a celula de cada monitor deste computador.
const screensKey = "remote_control_screens"

const maxScreens = 16

var screenName = regexp.MustCompile(`^[A-Za-z0-9._\-]{1,64}$`)

// Cell e uma celula da grelha, com o monitor principal deste computador em (0,0).
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Screens e a celula de cada monitor, pelo nome que o sistema lhe da.
type Screens map[string]Cell

func (s Screens) valid() bool {
	for name, cell := range s {
		if !screenName.MatchString(name) || abs(cell.X) > maxCell || abs(cell.Y) > maxCell {
			return false
		}
	}
	return len(s) <= maxScreens
}

// Value e Scan guardam o mapa como texto JSON ("" = sem disposicao).
func (s Screens) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "", nil
	}
	raw, err := json.Marshal(s)
	return string(raw), err
}

func (s *Screens) Scan(value any) error {
	text, _ := value.(string)
	*s = nil
	if text == "" {
		return nil
	}
	return json.Unmarshal([]byte(text), s)
}

// HomeScreens le a disposicao dos monitores deste computador.
func (s *Service) HomeScreens(ctx context.Context) (Screens, error) {
	var screens Screens
	err := s.db.QueryRowContext(ctx, `SELECT value FROM panel_config WHERE key = $1`, screensKey).Scan(&screens)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if screens == nil {
		screens = Screens{}
	}
	return screens, err
}

// SetHomeScreens grava-a e avisa o agente, que a aplica no sistema.
func (s *Service) SetHomeScreens(ctx context.Context, screens Screens) error {
	if !screens.valid() {
		return errors.New("disposição dos ecrãs inválida")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO panel_config (key, value, updated_at) VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP`, screensKey, screens)
	if err == nil {
		s.wake()
	}
	return err
}
