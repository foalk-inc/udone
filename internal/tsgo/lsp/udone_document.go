package lsp

// udone: answering for documents TypeScript does not read, for Server's
// document option. Not typescript-go's: internal/tsgo/patches/3-document.patch
// adds it, and sync applies that patch to each copy.

import (
	"context"

	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// withDocument gives req to the document option, before TypeScript, and
// sends its result when it answers a request. It reports whether the option
// handled req, which TypeScript then never sees.
func (s *Server) withDocument(ctx context.Context, req *lsproto.RequestMessage) (bool, error) {
	if s.document == nil {
		return false, nil
	}
	result, handled := s.document(ctx, req)
	if !handled {
		return false, nil
	}
	if req.ID == nil {
		return true, nil // a notification
	}
	return true, s.sendResult(req.ID, result)
}
