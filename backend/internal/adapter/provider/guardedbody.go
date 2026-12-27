package provider

import (
	"io"
	"sync/atomic"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const (
	// guardUnasked: no connection was ready for the message.
	guardUnasked int32 = iota
	// guardAsked: the permission was asked for and not given.
	guardAsked
	// guardOpen: the message may have left.
	guardOpen
	guardSealed
)

// guardedBody asks for permission before it gives away the first byte. The transport reads a body only when it has
// a connection to write to. The headers may leave earlier, but a provider cannot accept a request whose body breaks off.
type guardedBody struct {
	content        io.Reader
	isStillAllowed func() bool
	state          atomic.Int32
}

// Read is called by one goroutine of the transport, at the same time as seal in the worst case.
func (b *guardedBody) Read(buffer []byte) (int, error) {
	if b.state.CompareAndSwap(guardUnasked, guardAsked) && b.isStillAllowed() {
		b.state.CompareAndSwap(guardAsked, guardOpen)
	}
	if b.state.Load() != guardOpen {
		return 0, delivery.ErrHeldBack
	}
	return b.content.Read(buffer)
}

// Close belongs to io.ReadCloser. There is nothing to free.
func (b *guardedBody) Close() error { return nil }

// seal keeps a message inside that has not left yet, and returns how far it came.
func (b *guardedBody) seal() int32 { return b.state.Swap(guardSealed) }
