package lsp

// udone: answering for documents TypeScript does not read, for Server's
// document option. Not typescript-go's: internal/tsgo/patches/3-document.patch
// adds it, and sync applies that patch to each copy.

import (
	"context"

	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// withDocument gives req to the document option, before TypeScript, and
// sends its result when it answers a request: at once, or as work for the
// server to do apart from its loop when the result is a func() any. It
// reports whether the option handled req, which TypeScript then never sees.
func (s *Server) withDocument(ctx context.Context, req *lsproto.RequestMessage) (func() error, bool, error) {
	if s.document == nil {
		return nil, false, nil
	}
	result, handled := s.document(ctx, req)
	if !handled {
		return nil, false, nil
	}
	if req.ID == nil {
		return nil, true, nil // a notification
	}
	if answer, ok := result.(func() any); ok {
		return func() error {
			defer s.recover(req)
			return s.sendResult(req.ID, answer())
		}, true, nil
	}
	return nil, true, s.sendResult(req.ID, result)
}
