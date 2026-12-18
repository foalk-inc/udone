# TypeScript's compiler, copied

The packages here are typescript-go's (`github.com/microsoft/typescript-go`, Apache-2.0, see `LICENSE` and `NOTICE.txt`), at the module version in `VERSION`, without tests and with their imports rewritten to this directory. Only those udonels (`cmd/udonels`) needs are kept: udone itself imports none of them.

They are generated. Do not edit them; refresh them from the root of udone's module:

```sh
go run ./internal/tsgo/sync                      # again at VERSION
go run ./internal/tsgo/sync -version <version>   # at another version, recorded in VERSION
```

udone's own changes to the copy are in `patches/`, which sync applies after copying, in the order of their names: `1-hover.patch` lets udonels add the Baseline of a web feature to TypeScript's hover, `2-completion.patch` to its completions, and `3-document.patch` lets it answer for a document TypeScript does not read, such as a style sheet. Keep them small, and change the copy only through them: make a change as a patch with `git diff` from the root of udone's module, against the copy sync makes without it.
