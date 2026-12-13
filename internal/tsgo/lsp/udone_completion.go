package lsp

// udone: adding to completions, for Server's completion option. Not
// typescript-go's: internal/tsgo/patches/completion.patch adds it, and sync
// applies that patch to each copy.

import (
	"context"

	"github.com/foalk-inc/udone/internal/tsgo/ls"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// withCompletion lets completion add to the items of resp, in place.
func withCompletion(ctx context.Context, resp lsproto.CompletionResponse, completion func(context.Context, *ls.LanguageService, *lsproto.CompletionParams, []*lsproto.CompletionItem), languageService *ls.LanguageService, params *lsproto.CompletionParams) {
	if completion == nil {
		return
	}
	switch {
	case resp.List != nil:
		completion(ctx, languageService, params, resp.List.Items)
	case resp.Items != nil:
		completion(ctx, languageService, params, *resp.Items)
	}
}
