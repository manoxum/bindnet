package link

import "errors"

// change grava e recomeca do zero com a configuracao nova.
func (s *Supervisor) change(edit func(Config) (Config, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := edit(s.config)
	if err == nil {
		err = s.store.save(next)
	}
	if err != nil {
		return err
	}
	s.config = next
	if s.attempt != nil {
		s.attempt()
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

func (s *Supervisor) Configure(address, username, password string) error {
	return s.change(func(c Config) (Config, error) { return c.change(address, username, password) })
}

func (s *Supervisor) Forget() error {
	return s.change(func(Config) (Config, error) { return Config{}, nil })
}

func (s *Supervisor) Enable(on bool) error {
	return s.change(func(c Config) (Config, error) {
		if on && !c.ready() {
			return c, errors.New("configure primeiro o gateway, o utilizador e a senha")
		}
		c.Enabled = on
		return c, nil
	})
}

// Trust confirma a impressao digital que o painel mostrou; tem de ser a que esta a espera.
func (s *Supervisor) Trust(fingerprint string) error {
	waiting := s.Status()
	if waiting.State != StateTrust || fingerprint == "" || waiting.Fingerprint != fingerprint {
		return errors.New("nao ha nenhum certificado com essa impressao digital a espera")
	}
	return s.change(func(c Config) (Config, error) {
		if address(c) != waiting.Server {
			return c, errors.New("o gateway mudou entretanto")
		}
		c.Trusted = fingerprint
		return c, nil
	})
}
