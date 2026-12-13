package lsp

// udone: appending to a hover, for Server's hover option. Not
// typescript-go's: internal/tsgo/patches/1-hover.patch adds it, and sync applies
// that patch to each copy.

import (
	"context"

	"github.com/foalk-inc/udone/internal/tsgo/ls"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// withHover is resp with what hover gives for params after it, as Markdown,
// or that alone where TypeScript has no hover, such as on a string. Where
// hover gives nothing, or the client takes no Markdown, it is resp.
func withHover(ctx context.Context, resp lsproto.HoverResponse, hover func(context.Context, *ls.LanguageService, *lsproto.HoverParams) string, languageService *ls.LanguageService, params *lsproto.HoverParams) lsproto.HoverResponse {
	if hover == nil {
		return resp
	}
	if resp.Hover == nil {
		caps := lsproto.GetClientCapabilities(ctx)
		if lsproto.PreferredMarkupKind(caps.TextDocument.Hover.ContentFormat) != lsproto.MarkupKindMarkdown {
			return resp
		}
		more := hover(ctx, languageService, params)
		if more == "" {
			return resp
		}
		return lsproto.HoverOrNull{Hover: &lsproto.Hover{
			Contents: lsproto.MarkupContentOrStringOrMarkedStringWithLanguageOrMarkedStrings{
				MarkupContent: &lsproto.MarkupContent{Kind: lsproto.MarkupKindMarkdown, Value: more},
			},
		}}
	}
	if resp.Hover.Contents.MarkupContent == nil || resp.Hover.Contents.MarkupContent.Kind != lsproto.MarkupKindMarkdown {
		return resp
	}
	more := hover(ctx, languageService, params)
	if more == "" {
		return resp
	}
	content := *resp.Hover.Contents.MarkupContent
	content.Value += "\n\n---\n\n" + more
	hovered := *resp.Hover
	hovered.Contents.MarkupContent = &content
	return lsproto.HoverOrNull{Hover: &hovered}
}
