package ls

// udone: for a hover option of the language server. Not typescript-go's:
// internal/tsgo/patches/1-hover.patch adds it, and sync applies that patch to
// each copy.

import (
	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/ls/lsconv"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
	"github.com/foalk-inc/udone/internal/tsgo/spanmap"
)

// FileAndPosition is the source file the document at uri is, and the byte
// offset in it of position, which is in the encoding the client and the server
// agreed, UTF-16 by default; ok is false where the file has no such place.
func (l *LanguageService) FileAndPosition(uri lsproto.DocumentUri, position lsproto.Position) (file *ast.SourceFile, pos int, ok bool) {
	_, file = l.tryGetProgramAndFile(uri.FileName())
	if file == nil {
		return nil, 0, false
	}
	positions := lsconv.FromLSPPositionForSourceFile(l.converters, file, position, spanmap.FeatureHover)
	if len(positions) == 0 || !positions[0].Fidelity.IsSingleSegment() {
		return nil, 0, false
	}
	return positions[0].Script, int(positions[0].Position), true
}
