package panel

import (
	"context"
	"net/http"
)

// sessionRoutes lê o que só os diálogos das sessões precisam.
func (s *Server) sessionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/offer", func(w http.ResponseWriter, r *http.Request) {
		offer, err := s.App.Client().Offer(r.Context(), r.URL.Query().Get("id"))
		reply(w, offer, err)
	})
	mux.HandleFunc("GET /api/passwords", func(w http.ResponseWriter, r *http.Request) {
		passwords, err := s.App.Client().Passwords(r.Context())
		reply(w, passwords, err)
	})
}

// sessionActions são as ações das sessões e das senhas de acesso.
func (s *Server) sessionActions() map[string]func(context.Context, command) error {
	refreshed := func(run func(context.Context, command) error) func(context.Context, command) error {
		return func(ctx context.Context, c command) error {
			defer s.App.Refresh()
			return run(ctx, c)
		}
	}
	return map[string]func(context.Context, command) error{
		"display": refreshed(func(ctx context.Context, c command) error {
			return s.App.Client().DisplayAction(ctx, c.ID, c.Action, c.Terms)
		}),
		"display-layout": refreshed(func(ctx context.Context, c command) error {
			return s.App.Client().SetDisplayLayout(ctx, c.ID, c.Layout)
		}),
		"screens": refreshed(func(ctx context.Context, c command) error { return s.App.Client().SetScreens(ctx, c.Screens) }),
		"offer":   refreshed(func(ctx context.Context, c command) error { return s.App.Client().SetOffer(ctx, c.ID, c.Terms) }),
		// Retirar a senha só deste nó (as anteriores às senhas centrais).
		"control-password": refreshed(func(ctx context.Context, c command) error {
			return s.App.Client().SetControlPassword(ctx, c.ID, "", false)
		}),
		"password-save":   refreshed(func(ctx context.Context, c command) error { return s.App.Client().SavePassword(ctx, c.ID, c.Secret) }),
		"password-delete": refreshed(func(ctx context.Context, c command) error { return s.App.Client().DeletePassword(ctx, c.ID) }),
	}
}
