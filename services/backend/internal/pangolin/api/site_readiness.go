package api

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// Criar o container não confirma o registro WireGuard nem a rota no Cloud.
func (c *Client) WaitSiteOnline(ctx context.Context, siteID int) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	for {
		online, err := c.SiteOnline(ctx, siteID)
		if err != nil {
			return err
		}
		if online {
			return nil
		}
		timer := time.NewTimer(2 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("o túnel não ficou online no Pangolin dentro do prazo")
		case <-timer.C:
		}
	}
}

func (c *Client) SiteOnline(ctx context.Context, siteID int) (bool, error) {
	var site Site
	err := c.Call(ctx, "GET", "/site/"+strconv.Itoa(siteID), nil, &site)
	return site.Online, err
}
