import type { Framework } from "./compiler.ts";

export const defaultOpenFile = "src/App.tsx";

const appHTML = (title: string) => `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>${title}</title>
    <link rel="stylesheet" href="/src/style.css" />
    <!-- importmap -->
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
`;

const reactPkg = `{
  "private": true,
  "udone": {
    "plugins": ["commonjs", "react", "react-refresh"]
  },
  "dependencies": {
    "react": "^19.3.1",
    "react-dom": "^19.3.1",
    "react-refresh": "^0.19.0"
  }
}
`;

const solidPkg = `{
  "private": true,
  "udone": {
    "plugins": ["solid"]
  },
  "dependencies": {
    "@solidjs/web": "^2.0.5",
    "solid-js": "^2.0.5"
  }
}
`;

const preactPkg = `{
  "private": true,
  "udone": {
    "plugins": ["preact"]
  },
  "dependencies": {
    "preact": "^11.3.0"
  }
}
`;

function logoComponent(camel: boolean) {
  const cls = camel ? "className" : "class";
  const clip = camel ? "clipPath" : "clip-path";
  const cap = camel ? "strokeLinecap" : "stroke-linecap";
  const join = camel ? "strokeLinejoin" : "stroke-linejoin";
  const width = camel ? "strokeWidth" : "stroke-width";
  return `export function Logo() {
  return (
    <svg ${cls}="logo" viewBox="100 225 496 425" role="img" aria-label="udone">
      <defs>
        <path
          id="udone-body"
          d="M180 357C208 320 249 296 296 296C351 296 396 330 421 378C502 389 573 430 573 500C573 567 523 621 461 621C424 621 393 603 373 574C340 586 304 594 266 594C186 594 123 536 123 461C123 417 146 380 180 357Z"
        />
        <clipPath id="udone-clip">
          <use href="#udone-body" />
        </clipPath>
        <path id="udone-spark" d="M-15-29A15 15 0 0 1 15-29L11 29A11 11 0 0 1-11 29Z" />
      </defs>
      <g transform="translate(0 11)">
        <use href="#udone-body" fill="#fdf3dd" />
        <g ${clip}="url(#udone-clip)" fill="none" ${cap}="round">
          <path
            fill="#f8e0b4"
            d="M268 548C303 550 332 536 346 510C354 535 365 556 380 575C352 586 323 592 294 594C300 575 290 558 268 548Z"
          />
          <g stroke="#f7e2ba" ${width}="9">
            <path d="M433 399C438 439 465 458 496 474C522 487 536 501 531 514" />
            <path d="M475 421C486 443 514 453 537 468C553 479 562 491 564 504" />
          </g>
          <g stroke="#dfc293" ${width}="10">
            <path d="M236 340C297 318 348 355 385 417C422 479 441 529 491 540C521 547 550 537 580 515" />
            <path d="M174 369C232 332 299 357 339 420C379 483 391 543 438 570C471 589 511 588 548 568" />
            <path d="M346 510C332 538 305 550 274 550C217 550 170 504 170 454C170 420 196 397 231 397C285 397 322 447 346 510C362 552 387 585 428 606" />
          </g>
        </g>
        <use href="#udone-body" fill="none" stroke="#2c2627" ${width}="15" ${join}="round" />
        <g fill="#2c2627">
          <ellipse cx="208" cy="467" rx="12" ry="13" />
          <ellipse cx="296" cy="467" rx="12" ry="13" />
        </g>
        <path
          d="M240 483C245 497 259 497 264 483"
          fill="none"
          stroke="#2c2627"
          ${width}="10"
          ${cap}="round"
        />
        <g fill="#fb815c">
          <use href="#udone-spark" transform="translate(482 268) rotate(18)" />
          <use href="#udone-spark" transform="translate(541 303) rotate(44)" />
        </g>
      </g>
    </svg>
  );
}
`;
}

const reactLogo = logoComponent(true);
const standardLogo = logoComponent(false);

const sharedStyleCSS = `:root {
  color-scheme: light dark;
  --bg: #ffffff;
  --panel: #ffffff;
  --line: #e5e5ea;
  --text: #111113;
  --dim: #666670;
  --accent: #111113;
  --on-accent: #ffffff;
  --highlight: #f7d777;
  font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
}

@media (prefers-color-scheme: dark) {
  :root {
    --bg: #0a0a0c;
    --panel: #16161a;
    --line: #25252b;
    --text: #f2f2f5;
    --dim: #a1a1aa;
    --accent: #f2f2f5;
    --on-accent: #111113;
  }
}

* { box-sizing: border-box; }

body {
  margin: 0;
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 1.5rem;
  background:
    radial-gradient(36rem 22rem at 50% 10%, color-mix(in srgb, var(--highlight) 20%, transparent), transparent 70%),
    var(--bg);
  color: var(--text);
}

.app {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 0.9rem;
}

.logo {
  width: auto;
  height: 6.5rem;
  max-width: 100%;
  filter: drop-shadow(0 14px 28px rgb(0 0 0 / 0.14));
}

h1 {
  margin: 0;
  font-size: 1.85rem;
  letter-spacing: -0.03em;
}

.counter {
  margin-top: 0.25rem;
  padding: 0.65rem 1.35rem;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--accent);
  color: var(--on-accent);
  font: inherit;
  font-size: 0.95rem;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.12s ease;
}

.counter:hover { transform: translateY(-1px); }
.counter:active { transform: translateY(0); }

.hint {
  margin: 0.25rem 0 0;
  font-size: 0.85rem;
  color: var(--dim);
}

code {
  padding: 0.12rem 0.4rem;
  border-radius: 0.35rem;
  border: 1px solid var(--line);
  background: var(--panel);
  font-family: ui-monospace, "SF Mono", Menlo, Consolas, monospace;
  font-size: 0.85em;
}
`;

export const templates: Record<Framework, Record<string, string>> = {
  react: {
    "index.html": appHTML("udone + React"),
    "package.json": reactPkg,
    "src/main.tsx": `import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
`,
    "src/App.tsx": `import { Counter } from "./components/Counter.tsx";
import { Logo } from "./components/Logo.tsx";

export default function App() {
  return (
    <main className="app">
      <Logo />
      <h1>udone + React</h1>
      <Counter />
      <p className="hint">
        Edit <code>src/App.tsx</code> to see live updates.
      </p>
    </main>
  );
}
`,
    "src/components/Logo.tsx": reactLogo,
    "src/components/Counter.tsx": `import { useState } from "react";

export function Counter() {
  const [count, setCount] = useState(0);

  return (
    <button
      type="button"
      className="counter"
      onClick={() => setCount((c) => c + 1)}
    >
      count is {count}
    </button>
  );
}
`,
    "src/style.css": sharedStyleCSS,
  },

  solid: {
    "index.html": appHTML("udone + Solid"),
    "package.json": solidPkg,
    "src/main.tsx": `import { render } from "@solidjs/web";
import App from "./App.tsx";

render(() => <App />, document.getElementById("root")!);
`,
    "src/App.tsx": `import { Counter } from "./components/Counter.tsx";
import { Logo } from "./components/Logo.tsx";

export default function App() {
  return (
    <main class="app">
      <Logo />
      <h1>udone + Solid</h1>
      <Counter />
      <p class="hint">
        Edit <code>src/App.tsx</code> to see live updates.
      </p>
    </main>
  );
}
`,
    "src/components/Logo.tsx": standardLogo,
    "src/components/Counter.tsx": `import { createSignal } from "solid-js";

export function Counter() {
  const [count, setCount] = createSignal(0);

  return (
    <button
      type="button"
      class="counter"
      onClick={() => setCount((c) => c + 1)}
    >
      count is {count()}
    </button>
  );
}
`,
    "src/style.css": sharedStyleCSS,
  },

  preact: {
    "index.html": appHTML("udone + Preact"),
    "package.json": preactPkg,
    "src/main.tsx": `import { render } from "preact";
import App from "./App.tsx";

render(<App />, document.getElementById("root")!);
`,
    "src/App.tsx": `import { Counter } from "./components/Counter.tsx";
import { Logo } from "./components/Logo.tsx";

export default function App() {
  return (
    <main className="app">
      <Logo />
      <h1>udone + Preact</h1>
      <Counter />
      <p className="hint">
        Edit <code>src/App.tsx</code> to see live updates.
      </p>
    </main>
  );
}
`,
    "src/components/Logo.tsx": reactLogo,
    "src/components/Counter.tsx": `import { useState } from "preact/hooks";

export function Counter() {
  const [count, setCount] = useState(0);

  return (
    <button
      type="button"
      className="counter"
      onClick={() => setCount((c) => c + 1)}
    >
      count is {count}
    </button>
  );
}
`,
    "src/style.css": sharedStyleCSS,
  },
};
