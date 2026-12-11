package sandbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

// HTTPTimeout gives independent timeouts to acquire a pooled connection, connect,
// write and read. A nil phase has no limit; zero times out immediately.
type HTTPTimeout struct{ Connect, Read, Write, Pool *time.Duration }

func uniformHTTPTimeout(d *time.Duration) *HTTPTimeout {
	return &HTTPTimeout{Connect: d, Read: d, Write: d, Pool: d}
}

func (t *HTTPTimeout) validated() (*HTTPTimeout, error) {
	if t == nil {
		return nil, nil
	}
	for _, v := range []*time.Duration{t.Connect, t.Read, t.Write, t.Pool} {
		if v != nil && *v < 0 {
			return nil, errors.New("sandbox: HTTP timeouts cannot be negative")
		}
	}
	return &HTTPTimeout{cloneValue(t.Connect), cloneValue(t.Read), cloneValue(t.Write), cloneValue(t.Pool)}, nil
}

type phaseTimer struct {
	sync.Mutex
	timer      *time.Timer
	generation uint64
	cancel     context.CancelCauseFunc
}

func (p *phaseTimer) set(d *time.Duration) {
	p.Lock()
	defer p.Unlock()
	p.generation++
	if p.timer != nil {
		p.timer.Stop()
	}
	if d == nil {
		return
	}
	if *d == 0 {
		p.cancel(context.DeadlineExceeded)
		return
	}
	generation := p.generation
	p.timer = time.AfterFunc(*d, func() {
		p.Lock()
		defer p.Unlock()
		if generation == p.generation {
			p.cancel(context.DeadlineExceeded)
		}
	})
}

type activityBody struct {
	io.ReadCloser
	before  func()
	after   func()
	onClose func()
	cause   func() error
}

func (b *activityBody) Read(buf []byte) (int, error) {
	b.before()
	n, err := b.ReadCloser.Read(buf)
	if b.after != nil {
		b.after()
	}
	if err != nil && b.cause != nil {
		if cause := b.cause(); cause != nil {
			return n, cause
		}
	}
	return n, err
}
func (b *activityBody) Close() error {
	if b.onClose != nil {
		b.onClose()
	}
	return b.ReadCloser.Close()
}

func (t *HTTPTimeout) roundTrip(base http.RoundTripper, req *http.Request) (*http.Response, error) {
	if t == nil {
		return base.RoundTrip(req)
	}
	ctx, cancel := context.WithCancelCause(req.Context())
	p := &phaseTimer{cancel: cancel}
	finish := func() { p.set(nil); cancel(nil) }
	trace := &httptrace.ClientTrace{
		GetConn:           func(string) { p.set(t.Pool) },
		ConnectStart:      func(string, string) { p.set(t.Connect) },
		DNSStart:          func(httptrace.DNSStartInfo) { p.set(t.Connect) },
		TLSHandshakeStart: func() { p.set(t.Connect) },
		GotConn:           func(httptrace.GotConnInfo) { p.set(t.Write) },
		WroteRequest:      func(httptrace.WroteRequestInfo) { p.set(t.Read) },
	}
	req = req.WithContext(httptrace.WithClientTrace(ctx, trace))
	if req.Body != nil && req.Body != http.NoBody {
		req.Body = &activityBody{ReadCloser: req.Body, before: func() { p.set(t.Write) }}
	}
	// A custom RoundTripper may implement HTTP directly and emit no net/http
	// connection traces. Its response remains bounded by the read timeout.
	p.set(t.Read)
	resp, err := base.RoundTrip(req)
	p.set(nil)
	if err != nil {
		cause := context.Cause(ctx)
		finish()
		if cause != nil {
			return nil, cause
		}
		return nil, err
	}
	resp.Body = &activityBody{ReadCloser: resp.Body, before: func() { p.set(t.Read) }, after: func() { p.set(nil) }, onClose: finish, cause: func() error { return context.Cause(ctx) }}
	return resp, nil
}
