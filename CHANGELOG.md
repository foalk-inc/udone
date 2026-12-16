# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The docs say exactly what udone verifies on the way from npm to the page, by whom, against what, and what that does not cover, on a new page, Supply chain.
- [Moving from Vite](https://docs.udone.dev/from-vite) in the docs. `tidy` does not fetch Vite's own packages, such as `vite`, `@vitejs/plugin-react` and `vite-plugin-solid`, that an app moved from Vite still declares: it names them, for you to take out of `package.json`. In the benchmark's Vite app, `js.lock` holds 3 packages instead of 47. An import of one, such as `vite-ssg`, is an error that says it runs on Vite.
- `-offline`: make no request, using only what the cache holds, and fail naming the first thing it lacks. dev then serves every package from the cache, never from the CDN.
- `hono` plugin: JSX compiles for Hono's `hono/jsx/dom`.
- Your app's modules may import a package's style sheet, as `import "react-day-picker/style.css"`, the way they import their own: the import adds the sheet to the page, and `build` links it from `index.html` and hosts the fonts and images it refers to beside it. Before, `tidy` stopped with an error.
- CSS modules: `import styles from "./card.module.css"` gives the file's class names, each made its own, as `card_1a2b3c4d_title`, and adds its sheet to the page; `build` links the sheet from `index.html`. An edit to it in `dev` swaps the sheet, and reloads the page only when its classes change. An import of one of its names, as `import { title } from "./card.module.css"`, is an error that says to import it by default. Before, `dev` and `build` stopped with an error.
- `udone check` reports the app's type errors, one a line as `path:line:col: message`, and exits with 1 when there are any, as `go vet` does. It needs no Node.js, no `tsconfig.json` and no `node_modules`, and writes nothing into the app. TypeScript 7's compiler is in `udonels`, released beside udone, which udone downloads from its own release the first time it checks types, checked against the release's `SHA256SUMS`, so udone itself stays as small as it was. `udone env` prints the app as `udonels` takes it, as JSON.
- `udone check` knows which browsers support the web features your app uses, from web-features, the data behind Baseline on caniuse.com and MDN. With `udone check -baseline widely` (or `newly`, or a year such as `2024`), it reports each use beyond it, such as `document.startViewTransition` under `widely`, with the first version of each browser that supports it, and exits with 1 as for a type error. `udone check -browsers` prints the earliest version of each browser that runs the app, and the use that needs it. Your styles count too, in the style sheets under `src`, in `index.html`'s `<style>` elements and `style` attributes, and in JSX's `style`, a string or an object such as `style={{containerType: "inline-size"}}`: properties and their keywords, at-rules, media features and their values such as `(color-gamut: p3)`, pseudo-classes and pseudo-elements, functions such as `color-mix()`, units such as `dvh` and `cqi`, media queries' range syntax such as `(width >= 40rem)`, and nesting. `index.html` counts too, and so does the HTML of your JSX, such as `<dialog>` in a component: elements such as `<dialog>`, their attributes such as `loading` on `<img>` and the global `popover`, and those attributes' values such as `<input type="date">` and `hidden="until-found"`, in JSX when they are strings; not the hints of `<meta name>`, `<meta http-equiv>` and `<link rel>`, such as `<meta name="theme-color">`, which a browser that does not know them ignores. Nor does CSS that only finishes how the page looks or feels, which a browser without it skips, such as `cursor`, `text-wrap: pretty`, `scrollbar-color` and `accent-color`; the editor's hover still shows it. Tailwind's own at-rules, such as `@apply`, do not count in a sheet the `tailwind` plugin compiles. `-browsers` also counts what the app needs though its source does not use it: import maps, for every app, and what Tailwind's output uses, with the `tailwind` plugin.
- Tests beside your modules, below `src`, named as Deno, Vitest and Jest name them (`a_test.ts`, `a.test.tsx`, `a.spec.ts`), are not the app: `dev` does not serve them, `build` leaves them out of `dist`, and an app module or `index.html` that loads one is an error. `tidy` no longer adds what only tests import, such as `@std/assert`, to `dependencies`: declare in `devDependencies` what `check` needs for their types. A dependency that only tests still mention is kept, as before. `check` checks the tests' types as before.
- `udone dev` checks the types too, in the background, and prints the type errors whenever they change, as a block headed `type errors now:`, so the block printed last is where the app stands. It prints the browsers that run the app too, as `udone check -browsers` counts them, whenever they change, such as `Runs in Chrome 123, Edge 123, Firefox 120, Safari 17.5`; when it cannot fetch web-features, as offline with an empty cache, it says so once and checks the types alone. The page never waits for it; `-check=false` turns it off.
- `udone dev` proxies path prefixes to a backend, as Vite's `server.proxy` does: with `"udone": {"proxy": {"/api": "http://127.0.0.1:8080"}}` in `package.json`, a request whose path starts with `/api` goes to that origin, path and query kept, so the app fetches `/api/users` with no CORS in development. The longest prefix wins, WebSocket upgrades pass through, and the backend gets its own `Host` with the page's in `X-Forwarded-Host`. An origin written `"$DEV_API_BASE"` comes from that environment variable, and its prefix is not proxied while the variable is unset. `build` ignores it. A target may be written in Vite's object form too, as `{"target": "http://127.0.0.1:8080", "changeOrigin": true}`, as you would paste it from `vite.config.ts`; `changeOrigin` and `ws` may be `true`, which udone always does, and any other key, such as `rewrite`, is an error that names it.

### Changed

- **Breaking:** udone reads no aliases ([ADR 0013](https://github.com/udone-dev/udone/discussions/247)). `@/` is always `src/`, with nothing to declare, as shadcn/ui and Next.js write it: `@/lib/utils` is `src/lib/utils.ts` from every module, in dev, built, in `udone check` and in the editor. An import may also start at the app's root, the directory of `package.json` and `index.html`, as `/src/lib/utils`, as the browser takes a URL from the page. Other aliases, such as `~/`, are gone; `tidy` names each import that still uses one.
- **Breaking:** Your editor gets the app's types from `udonels`, TypeScript 7's language server with what `udone check` knows: the packages' types in udone's cache, how your JSX compiles. Hovering over a web feature, such as `document.startViewTransition`, shows its Baseline after TypeScript's text, as caniuse.com does, and so does hovering over the CSS of a JSX `style`, such as `containerType` in `style={{containerType: "inline-size"}}`, or of a style sheet, or of `index.html`'s CSS, elements and attributes, when the editor starts `udonels` for CSS and HTML too; a completion notes it beside the name when the feature is not yet widely available, such as `Baseline 2025` or `Limited availability`. Have the editor start `udonels` with the app's directory, and again after `tidy` changes the packages; udone puts it beside itself, on your `PATH`, the first time it checks types, and `udone upgrade` keeps it with udone. udone writes no `tsconfig.json` for the editor any more: `udone.compilerOptions` and `"tsconfig": true` in `package.json` are gone, and the templates have no `tsconfig.json`. udone reads no `tsconfig.json`; keep one for other tools if you like. To move an app made with 0.4.0: delete the `tsconfig.json` udone wrote, which starts `// Written by udone`; take `/tsconfig.json` out of `.gitignore` and `"tsconfig": true` out of `package.json`; and drop `udone.compilerOptions`, rewriting the imports its aliases served as the entry on aliases above says.
- **Breaking:** the framework your JSX compiles for is a runtime plugin, `react`, `preact`, `solid` or `hono`, turned on in `"udone": {"plugins": [...]}`, not the package `package.json` declares. Add yours: `tidy`, `dev` and `build` name it when the app imports a framework without one, and `check` notes it when `package.json` declares one. An app has one runtime at most, and importing another framework than its runtime is an error; `react-refresh` needs `react`, and `preact-compat` needs `preact`. The templates turn theirs on.
- **Breaking:** Your app's modules may `import "./index.css"` with no plugin: the import adds the style sheet to the page, once however many modules import it, and `build` links the sheets from `index.html`, by names that carry their content's hash, so no page shows unstyled first. The `css-import` plugin is gone; take it out of `package.json`.
- **Breaking:** Your app's imports may leave out the extension, or name a folder for its index file, with no plugin; the `ts-resolve` plugin is gone: take it out of `package.json`.
- `build` has the app's bundle import each package once, whatever number of modules import it, with one name for each thing it imports, where every module had its own import of the package under names of its own. In the benchmark's app of 1000 components, the bundle is 165 kB instead of 256 kB, 11 kB gzipped instead of 29, and the page transfers 86 kB instead of 104 (Vite's: 81). On the benchmark's runner, over emulated networks, the page now loads 1–4% behind Vite's instead of 4–7%; on Windows it loads 4–7% sooner than before. The second pass this takes adds about 25 ms to a rebuild of that app.
- The `commonjs` plugin's loader in `dev` runs each CommonJS file as a classic script from a `blob:` URL, not through `new Function`, so a page's Content Security Policy needs `blob:` in `script-src`, not `unsafe-eval`. In a build, only a CommonJS file without `"use strict"` still needs `unsafe-eval`.
- `dev`, with the packages in the cache, serves a CommonJS file that starts with `"use strict"`, and requires only files that do too, as an ES module of its own, as `build` writes it, rather than running it through the `commonjs` plugin's loader. The browser keeps the module, at a URL that changes each time `dev` starts, and the code it compiled from it, so a reload does not compile React again: in headless Edge on Windows, a reload of the React counter shows the page in about 76 ms instead of 128, and a first load in 136 ms instead of 158. Other files, and packages that `dev` takes from the CDN, still go through the loader, which needs no `unsafe-eval` either way.
- `vite.config.*` and other package managers' lockfiles, such as `package-lock.json` and `pnpm-lock.yaml`, stay out of the build and are not served by `dev`, as `package.json` and `js.lock` are not.
- `build` loads a CommonJS file that a package's name points at, and that no other file requires, without udone's wrapper: the import map points at the file's module, which runs the file and exports what the wrapper did. The React counter's page makes 11 requests instead of 13, as `react-dom/client` and `react/jsx-runtime` lose their wrappers, which saves it a round trip over HTTP/1.1.
- `build` writes the CommonJS files that only one file a package's name points at reaches into that file's module, and loads a file that another file requires, such as `react`'s, without a wrapper too. `react-dom/client` is one request instead of four, and the React counter's page makes 7 requests instead of 11, few enough for the browser's six connections over HTTP/1.1: there it loads in 261 ms instead of 336 on a 100 ms round trip, on the benchmark's runner (Vite's: 253 ms), and an app of 1000 components in 334 ms instead of 374.
- `build` writes the ES module files that only one file a package's name points at reaches into that file's module, as it does for CommonJS: a file that several entries of the package import keeps its own, so it still runs once. `@solidjs/signals` is one request instead of 44, and the Solid counter's page makes 7 requests instead of 50 and transfers 74 kB instead of 115. Over HTTP/1.1 with a 100 ms round trip it loads in 320 ms instead of 1272, and over HTTP/2 in 313 ms instead of 349 (Edge on Windows).
- `build`, and `dev` for each module, find out whether a file of the app links outside it by looking up each folder once, not every folder of the path for every file. On Windows, building an app of 1,000 components takes about 0.85 s instead of 1.5 s.
- With the `tailwind` plugin, `dev` keeps Tailwind running in its watch mode, one for each style sheet the page loads, and serves the CSS it made last, rather than starting Tailwind for each request. A style reaches the page within about a tenth of a second of a save, and the page loads the sheet again only when its classes changed; reloading the page costs no compile. On Windows, in an app of 3000 components, a compile took about 1 s. The first download of Tailwind no longer holds up `dev`: the page and its modules load meanwhile, and only the style sheets wait. Where file notifications do not arrive, as for an app on Windows' drive under WSL, `dev` notices and has Tailwind poll, with a warning.
- `build` keeps what it compiled in one file per app in its cache, not one file per module, which cost more to write than to compile. On Windows, the first build of an app of 1000 components takes about 0.8 s instead of 2.5 s; on Linux, about 0.43 s instead of 0.47 s. The `.js` files that earlier versions kept below `compiled` in the cache are no longer read; you may delete them.
- The first `tidy`, and the first compile of a Solid app, ready udone's WASM on every CPU: on the benchmark's 4-CPU runner, making its machine code takes 0.87 s instead of 1.79 s.
- `dev` and `build` read `js.lock` themselves when udone wrote it and `package.json` still asks for what it locks, rather than running udone's resolver: a React or Preact app's `dev` no longer loads the resolver at all. On the benchmark's runner, `dev` of the React example with an empty cache answers in about 22 ms, as with a warm one, instead of 178 ms. A lock edited by hand, or a range other than the common forms (`^1.2.3`, `~1.2`, `1.x`, `*`, ...), goes to the resolver as before.
- `dev` answers sooner in a large React or Preact app: to check that the import map covers the app, it reads each module once, not compiling its JSX first and then reading the result. On the benchmark's runner, `dev` of an app of 1000 components answers in about 0.12 s instead of 0.3 s, ahead of Vite's 0.29 s. `tidy` reads the app the same way.
- `dev`, `build` and `tidy` start sooner the first time on a machine, or with an empty cache: resolving what `js.lock` already says runs udone's resolver in an interpreter rather than first making its machine code, which took seconds and is kept for later. On Windows, `dev` of the React example with an empty cache answers in about 0.45 s instead of 2.5 s.
- `build` minifies the packages while it bundles the app, rather than after. On Linux, the first build of an app of 1000 components, with nothing minified or compiled kept, takes about 40 to 75 ms less.
- `build` has esbuild read a React or Preact app's TSX and JSX as it bundles them, rather than compile each file first and read what that gives: one pass, not two. On Linux, the first build of an app of 1000 components, with nothing minified or compiled kept, takes about 180 ms less (504 ms to 318 ms on a 4-core WSL machine); a rebuild with all of it kept is no slower.
- `build` reads the app's modules once, not twice: the bundle finds the packages they import, which `build` checks `js.importmap.json` against. An app of 1000 components builds in 191 ms instead of 225 ms on the benchmark's runner.

### Fixed

- Several udone commands started at once with an empty cache, such as `udone dev` and `udone build` side by side, all start. On Windows, one could fail with `Access is denied` while another wrote the same compiled Solid compiler to the cache; a command that cannot write or read that cache now compiles the Solid compiler without it.
- A page `build` wrote loads on hosts that redirect a URL with `@` to its percent-encoded form, as Cloudflare does; React rendered nothing there, loaded twice. The output has no `@` in its paths: udone's files are below `udone/`, not `@udone/`, and each package below `udone/npm/<hash>/` as `react/19.3.1/` or `radix-ui/react-dialog/1.1.0/`. Serve `udone/*` as the hashed files. A package's own file with `@` in its name, such as `logo@2x.png`, keeps it.
- A string in your app's code equal to a package's name, such as the class name `"lucide"` beside named imports from `lucide`, no longer counts as using the whole package: only `import * as`, `export * from`, `import()` and `require()` do. `tidy` and `build` no longer warn that the app uses it as a whole, and `build` ships just the files of the names the app imports, not all 2,193 of lucide's.
- `tidy`'s list of the plugins an app needs names the app's file that imports a CommonJS package, such as `src/Counter.tsx`, instead of a path relative to the directory udone ran in.
- A global of window alone, such as `requestIdleCallback`, counts as a web feature: `udone check -baseline` and the editor's hover missed it, which browser-compat-data names by `Window`.
- With the `commonjs` plugin, an ES module of a package may import a CommonJS file of its own by a relative path, as eventemitter3's `index.mjs` imports `"./index.js"`, so recharts, and shadcn/ui's charts with it, now work. `dev` sends the file's URL to a wrapper, as for a CommonJS package, and `build` makes the file export what that wrapper would. `tidy` used to stop on such an import.
- The Windows installer (`irm https://udone.dev/install.ps1 | iex`) leaves your PowerShell session as it found it: it used to set `$ErrorActionPreference` to `Stop` there, and leave its own variables behind. In Windows PowerShell, it also no longer draws the download's progress, which slowed the download down.
- The installer for macOS and Linux (`curl -fsSL https://udone.dev/install.sh | sh`) runs nothing if the download is cut short. It used to run whatever part of the script had arrived.
- `tidy` prints what it added to and removed from `package.json` only once it has written it. When it failed, it used to print them too, though `package.json` was left as it was.
- The `tailwind` plugin compiles a style sheet that reaches Tailwind only through a sheet of your own, such as `@import "./theme.css"` where `theme.css` imports `tailwindcss`. Before, `dev` and `build` served it as written, so the page got Tailwind's directives and none of its classes.
- `udone check`, and the type check of `udone dev`, fetch the packages of types, such as `@types/react`, themselves. Before, they reported React's types as missing on a fresh cache.
- A style sheet of your own, under `src`, may `@import` a package's sheet by its name, as `@import "@fontsource/m-plus-rounded-1c/700.css"`: `tidy` records the sheet at its locked version, with the fonts it refers to, and `dev` and `build` point the `@import` at that file, which `build` hosts. Before, the browser asked for `/src/@fontsource/...`, beside your sheet, and the font never loaded. A CSS module may `@import` a package's sheet the same way: the sheet loads on its own, so its class names stay as the package's markup uses them, not made the module's own. A sheet Tailwind compiles keeps its `@import`s as written.
- `dev` reloads the page when index.html changes, so a class added there gets its Tailwind style, and an edit to the page shows without reloading it yourself.

## [v0.4.0] - 2026-12-11

### Added

- `react-refresh` plugin: edits to React components keep their state in `dev`. The `react` template turns it on.
- Types in your editor, without `node_modules`: with `"udone": {"tsconfig": true}` in `package.json`, udone writes the app's `tsconfig.json`, pointing every import at its types in the cache. `tidy` writes it, and `dev` keeps it up to date in the background. The templates turn it on. Put TypeScript options in `package.json`, under `udone.compilerOptions`. The `react` template declares `@types/react` and `@types/react-dom`.
- `tailwind` plugin: `dev` and `build` compile Tailwind CSS 4 with Tailwind's standalone executable, without Node.js. A style sheet that imports Tailwind without the plugin is now an error.
- `ts-resolve` plugin: your app's imports may leave out the extension, name a folder for its index file, or use an alias declared in `package.json`, such as `@/lib/utils`. udone reads no `tsconfig.json`.
- `css-import` plugin: your app's modules may `import "./index.css"`.
- Your app's modules may import an image, a font, a video and the like for its URL, as `import logo from "./logo.svg"`, with no plugin: udone writes the import as `new URL("./logo.svg", import.meta.url).href`, which a browser takes as is. `tidy` used to stop on such an import.
- `vite-env` plugin: your app's modules may read `import.meta.env` as Vite defines it, with the `VITE_` variables of `.env`, `.env.local`, `.env.[mode]`, `.env.[mode].local` and the environment, and `MODE`, `DEV`, `PROD`, `SSR` and `BASE_URL`. `build` warns of a name the app reads that has no value.
- `tidy` names every plugin the app needs and does not have, with what needs each, and the `"udone"` field that turns them on. An unknown plugin's error lists the plugins with what each does.
- `build` names the files it bundles the app into by their content, as `src/main.1a2b3c4d.js`, so a host can serve them `immutable` for a year and a returning visit loads the app without asking.
- `build` names udone's own modules (the CommonJS loader and wrappers, the barrels' wrappers) by their content too, and writes each style sheet under `src` also as `src/style.1a2b3c4d.css`, which index.html links to. A returning visit then asks the host for index.html alone.

An import of a style sheet or of JSON that a browser cannot load, and a read of `import.meta.env` without the `vite-env` plugin, are now errors, where they used to build into a blank page.

### Changed

- `build` writes the package files the page loads into its output, below `@udone/npm/`, minified with their license comments kept, and the page loads them from its own host instead of jsDelivr. They are still one file per package file, each checked against its recorded hash before it is minified and by the browser against the hash of the file as written. With the `commonjs` plugin, each CommonJS file becomes an ES module, so the built page needs no loader, and files that only pass on another's exports, such as `react/index.js`, are left out. The React counter's first load over HTTP/2 at 50 ms is ready in 170 ms instead of 205 (Vite: 156), over HTTP/1.1 at 100 ms in 363 ms instead of 451 (Vite: 254). `build` now needs the package files: it fetches them into the cache if they are not there. `-cdn` is a `dev` flag only.
- `dev` checks the import map after an edit against the module you edited instead of walking the whole app, unless the module imports something new: in an app of 1000 components an edit to a component shows in 14 ms instead of 425 (Vite: 51–73).
- `dev` looks at the file a notification names at once instead of 5 ms later: an edit to a style sheet shows in 6 ms instead of 12, as soon as with Vite.
- With the `react-refresh` plugin, an edit to a component shows as soon as its module arrives, not 30 ms later: in `udone dev` on the React example it now takes 18 ms instead of 45 (Vite: 23).
- `dev` notices edits through file notifications instead of looking every 100 ms, so they reach the page sooner. Where notifications don't work, it still looks: every 100 ms if it can't watch at all, and every second otherwise.
- With the `commonjs` plugin, `build` preloads the CommonJS files the page needs, so they load alongside the modules instead of after them. `udone tidy` records which files those are.
- `build` bundles the app's own modules into one file per page, so a large app loads in a few requests. Packages are still not bundled.
- `build`, `tidy` and `dev` find the files a large app imports much faster: an app of 1000 components built in 1.2 s instead of 41 s on Windows.
- `dev` serves each module of a large app faster, so its first page shows sooner: it no longer looks for an import of a package among the app's files unless an alias or the app's own name could put it there.

## [v0.3.0] - 2026-12-10

### Added

- `udone upgrade` replaces udone with the latest release, or the one `UDONE_VERSION` names.

### Changed

- **Breaking:** `udone update` is now `udone tidy -u`.

### Fixed

- The installers no longer stop when `gh` is installed but not logged in. They check the checksum, and print the command that verifies where the binary was built.

## [v0.2.0] - 2026-12-10

### Added

- Packages whose entry only re-exports, such as icon libraries, load just what the app imports.
- `tidy`, `dev` and `build` warn when the way a package is imported makes the page load all of it. `dev` says it in the browser console too.

### Fixed

- Packages whose relative imports leave out the extension, such as Radix, now load.

## [v0.1.1] - 2026-12-10

### Fixed

- `new` and `tidy` work on Windows when the app and the cache are on different drives.

## [v0.1.0] - 2026-12-10

### Added

- First release: one binary that makes, serves and builds React, Preact and Solid apps without Node.js.
