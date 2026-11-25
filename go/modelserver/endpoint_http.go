package modelserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"
)

func (p *endpointPolicy) httpClientFor(endpoint *url.URL) *http.Client {
	base := p.base.HTTP
	if base == nil {
		base = http.DefaultClient
	}
	client := *base
	client.Transport = cloneTransport(base.Transport)
	client.CheckRedirect = redirectPolicy(base.CheckRedirect, endpoint)
	if transport, ok := client.Transport.(*http.Transport); ok {
		dialer := restrictedDialer{dialer: net.Dialer{Timeout: 30 * time.Second}, loopback: isLoopbackURL(endpoint)}
		transport.DialContext = dialer.DialContext
	}
	return &client
}

func cloneTransport(value http.RoundTripper) http.RoundTripper {
	if value == nil {
		return http.DefaultTransport.(*http.Transport).Clone()
	}
	transport, ok := value.(*http.Transport)
	if !ok {
		return value
	}
	return transport.Clone()
}

func redirectPolicy(previous func(*http.Request,
	[]*http.Request) error, endpoint *url.URL) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if err := previousRedirect(previous, req, via); err != nil {
			return err
		}
		if !sameEndpoint(req.URL, endpoint) {
			return endpointError(req.URL, endpoint, errors.New("cross-endpoint redirect"))
		}
		return nil
	}
}

func previousRedirect(previous func(*http.Request,
	[]*http.Request) error, req *http.Request, via []*http.Request) error {
	if previous == nil {
		return nil
	}
	return previous(req, via)
}

type restrictedDialer struct {
	dialer   net.Dialer
	loopback bool
}

func (d restrictedDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if d.loopback {
		return d.dialLoopback(ctx, network, host, port)
	}
	return d.dialer.DialContext(ctx, network, address)
}

func (d restrictedDialer) dialLoopback(ctx context.Context, network, host, port string) (net.Conn, error) {
	ip := net.ParseIP(host)
	if ip == nil {
		return d.dialHostname(ctx, network, host, port)
	}
	if !ip.IsLoopback() {
		return nil, errors.New("provider endpoint resolved outside loopback")
	}
	return d.dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
}

func (d restrictedDialer) dialHostname(ctx context.Context, network, host, port string) (net.Conn, error) {
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	ip := firstLoopback(addresses)
	if ip == nil {
		return nil, errors.New("provider endpoint resolved outside loopback")
	}
	return d.dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
}

func firstLoopback(addresses []net.IPAddr) net.IP {
	for _, address := range addresses {
		if address.IP.IsLoopback() {
			return address.IP
		}
	}
	return nil
}
