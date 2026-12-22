package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"io"
	"net"
	"net/http"
	"sync"
)

func (p *Pool) ClientFor(policy selection.Policy) *http.Client {
	return &http.Client{Transport: transport{p, policy},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

type transport struct {
	pool   *Pool
	policy selection.Policy
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	e, err := t.pool.acquire(req.Context(), t.policy)
	if err != nil {
		return nil, err
	}
	res, err := e.worker.ClientFor(e.policy).Transport.RoundTrip(req)
	if err != nil {
		t.pool.release(e)
		return nil, err
	}
	res.Body = &body{ReadCloser: res.Body, release: func() { t.pool.release(e) }}
	return res, nil
}

type body struct {
	io.ReadCloser
	once    sync.Once
	release func()
}

func (b *body) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(b.release)
	return err
}

func (p *Pool) DialFor(ctx context.Context, policy selection.Policy, target string) (net.Conn, error) {
	e, err := p.acquire(ctx, policy)
	if err != nil {
		return nil, err
	}
	conn, err := e.worker.DialFor(ctx, e.policy, target)
	if err != nil {
		p.release(e)
		return nil, err
	}
	return &connection{Conn: conn, release: func() { p.release(e) }}, nil
}

type connection struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *connection) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.release)
	return err
}
