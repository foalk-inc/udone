<p align="center">
  <a href="https://udone.dev"><img src="site/logo.svg" alt="udone" width="300"></a>
</p>

<p align="center"><strong>Instant web apps. Just add code.</strong></p>

<p align="center">
  <a href="https://github.com/udone-dev/udone/actions/workflows/ci.yml"><img src="https://github.com/udone-dev/udone/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/udone-dev/udone/releases/latest"><img src="https://img.shields.io/github/v/release/udone-dev/udone" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/udone-dev/udone" alt="MIT license"></a>
</p>

udone is a frontend toolchain without Node.js or `node_modules`, built on what browsers already provide: native ES modules and import maps. It is one binary with the Solid compiler built in. [Solid](https://www.solidjs.com/) 2.0 is the first target; [React](https://react.dev/) and [Preact](https://preactjs.com/) work too.

> **Versioning.** udone follows semantic versioning: while it is 0.x, a change that breaks commands, flags or file formats raises the minor version.

## Install

```sh
curl -fsSL https://udone.dev/install.sh | sh        # macOS, Linux
irm https://udone.dev/install.ps1 | iex             # Windows (PowerShell)
```

The installer puts the binary from the [latest release](https://github.com/udone-dev/udone/releases/latest) in `~/.udone/bin`, after checking it against the release's `SHA256SUMS`. `udone upgrade` updates it later.

## Quick start

```sh
udone new my-app        # -template react (default), preact or solid
cd my-app
udone dev               # http://127.0.0.1:5199/, edits apply as you save
udone build             # static files in dist/
udone check             # the type errors; -baseline widely adds newer web features
```

`udone tidy` makes `package.json` and `js.lock` match what `src` imports.

- Docs: [docs.udone.dev](https://docs.udone.dev)
- Try it in the browser: [play.udone.dev](https://play.udone.dev)

## Developing udone

See [CONTRIBUTING.md](CONTRIBUTING.md) to build, run and test udone from source.

## License

[MIT](LICENSE)
