package link

import (
	"context"
	"errors"
	"time"

	"bindnet/vpn-snx/internal/client"
)

// arrival e quanto o tunel pode demorar a aparecer depois de o SNX dizer que ligou.
const arrival = 10

// follow vigia o tunel. So volta sem erro se ctx acabar.
func (s *Supervisor) follow(ctx context.Context, session client.Session) error {
	since, missing := time.Now(), 0
	for seen := false; ; {
		tunnel := s.tunnel(ctx)
		if ctx.Err() != nil {
			return nil
		}
		switch {
		case tunnel != nil:
			seen, missing = true, 0
			s.set(ctx, func(status *Status) {
				status.State, status.Error, status.Session, status.Since = StateConnected, "", session, &since
				status.Networks, status.Skipped = append([]string{}, tunnel.Networks...), tunnel.Skipped
			})
		case seen:
			return errors.New("o tunel caiu")
		default:
			if missing++; missing > arrival {
				return errors.New("o SNX ligou, mas nao abriu o tunel")
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(s.watch):
		}
	}
}
