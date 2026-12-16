import { For, Show } from "solid-js";

const repo = "https://github.com/udone-dev/udone";

interface Item {
  readonly name: string;
  readonly body: string;
  readonly link?: { readonly href: string; readonly label: string };
}

interface Milestone {
  readonly title: string;
  readonly status: string;
  readonly summary: string;
  readonly items: readonly Item[];
}

// direction is what udone stands for: the lines the team holds while it plans.
const direction: readonly Item[] = [
  {
    name: "Your machine stays yours",
    body:
      "Packages never run with your machine's rights: no install scripts, no config files that execute, no test runner with full access. Code runs where it belongs, in a browser's sandbox.",
    link: { href: `${repo}/pull/382`, label: "The rule" },
  },
  {
    name: "Nothing hidden inside",
    body:
      "udone carries no JavaScript engine. When code has to run, a real browser runs it: one udone fetches and verifies, or your own.",
    link: { href: `${repo}/discussions/267`, label: "Why" },
  },
  {
    name: "Web standards, no Node.js",
    body:
      "ES modules, import maps and the npm packages you already use, without node_modules and without the npm CLI.",
    link: { href: `${repo}/discussions/374`, label: "Why" },
  },
  {
    name: "Tests on the real thing",
    body:
      "Your tests run in a real browser, so the DOM, Web Audio and workers behave exactly as they do for your users.",
    link: { href: `${repo}/discussions/383`, label: "Why" },
  },
  {
    name: "Proven on a live product",
    body:
      "We run udone on the frontend of a production app. Every snag becomes a fix in udone, never a workaround in the app.",
  },
];

// milestones is written by hand, from what the team has decided, not from the
// issue tracker: an item appears here once it is a plan, and moves when the
// plan does.
const milestones: readonly Milestone[] = [
  {
    title: "0.5.0",
    status: "Coming next",
    summary: "Bring your Vite app over as it is.",
    items: [
      {
        name: "Move from Vite in minutes",
        body:
          "Your folders, your @/ imports and your dev workflow keep working, with nothing new to configure. A step-by-step guide shows the way.",
        link: { href: "https://docs.udone.dev/from-vite", label: "Guide" },
      },
      {
        name: "Type errors without Node.js",
        body:
          "udone check finds your type errors and tells you which browsers support the web features you use.",
      },
      {
        name: "CSS the way you write it",
        body: "Style sheets from packages, @import, and CSS modules, out of the box.",
      },
      {
        name: "A dev server that fits your stack",
        body: "Proxy to your backend, keep tests next to your code, serve your static files.",
      },
      {
        name: "Leaner builds",
        body: "Ship only what the page uses, and load only the parts of a package your app needs.",
      },
    ],
  },
  {
    title: "0.6.0",
    status: "In progress",
    summary: "Pages as light as a bundler's, and tests in a real browser.",
    items: [
      {
        name: "More of the ecosystem",
        body: "Packages from JSR, and your own packages side by side in one repository.",
        link: { href: `${repo}/issues/222`, label: "Issue" },
      },
      {
        name: "udone test",
        body: "Run your tests in a real browser with one command. Nothing else to install.",
        link: { href: `${repo}/issues/259`, label: "Issue" },
      },
      {
        name: "Lighter pages",
        body:
          "Each route loads only its own code, unused package code is dropped, and style sheets arrive as one file.",
        link: { href: `${repo}/issues/109`, label: "Issue" },
      },
      {
        name: "Faster, every day",
        body: "Quicker starts and rebuilds in dev and build.",
      },
    ],
  },
  {
    title: "0.7.0",
    status: "Being designed",
    summary: "The rest of frontend work, without Node.js.",
    items: [
      {
        name: "Ship your own packages",
        body:
          "Tag a version and udone makes the release, ready for other udone apps, and for npm and JSR if you want them.",
        link: { href: `${repo}/discussions/375`, label: "Discussion" },
      },
      {
        name: "Scripts in a sandbox",
        body:
          "Code generators run in a browser, write only the files you approve, and stay offline unless you allow the network.",
        link: { href: `${repo}/discussions/376`, label: "Discussion" },
      },
      {
        name: "Deterministic tests for workers and audio",
        body:
          "One virtual clock across the page, its workers and its audio: no flaky timers, no waiting.",
        link: { href: `${repo}/discussions/383`, label: "Discussion" },
      },
    ],
  },
];

function Items(props: { readonly items: readonly Item[] }) {
  return (
    <ul class="milestone-items">
      <For each={props.items}>
        {(item) => (
          <li>
            <h3>{item.name}</h3>
            <p>
              {item.body}{" "}
              <Show when={item.link}>
                {(link) => <a href={link().href}>{link().label}</a>}
              </Show>
            </p>
          </li>
        )}
      </For>
    </ul>
  );
}

export default function Milestones() {
  document.title = "Milestones · udone";
  return (
    <>
      <section class="section" aria-labelledby="direction-title">
        <p class="kicker">Roadmap</p>
        <h1 id="direction-title" class="section-title">Where udone is going</h1>
        <p class="section-lead">
          A frontend toolchain that needs no Node.js, runs no package code on your machine, and gets
          lighter with every release. Here is what is shipping and what comes next, chosen by the team.
        </p>
        <h2 class="milestone-heading">What we stand for</h2>
        <Items items={direction} />
      </section>

      <For each={milestones}>
        {(milestone) => (
          <section class="section" aria-label={milestone.title}>
            <p class="kicker">{milestone.status}</p>
            <h2 class="section-title">{milestone.title}</h2>
            <p class="section-lead">{milestone.summary}</p>
            <Items items={milestone.items} />
          </section>
        )}
      </For>
      <div class="milestones-end" />
    </>
  );
}
