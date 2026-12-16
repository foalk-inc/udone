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

// direction is why the milestones below are what they are: the lines the
// team holds while it plans.
const direction: readonly Item[] = [
  {
    name: "Package code never runs with your machine's rights",
    body:
      "The browser's sandbox is the point. udone runs no install scripts and no package code while it resolves, builds or checks; tests and scripts run in a browser too. A Node toolchain cannot draw this line: install scripts, config files and test runners all run with full access to your machine.",
    link: { href: `${repo}/pull/382`, label: "Rule" },
  },
  {
    name: "No JavaScript runtime inside udone",
    body:
      "udone will not embed an engine, not even for tests. When code has to run, a real browser runs it beside udone: chrome-headless-shell, which udone fetches and checks, or the browser you name with one setting, UDONE_BROWSER.",
    link: { href: `${repo}/discussions/267`, label: "Discussion" },
  },
  {
    name: "Standards first, Node and npm's CLI not needed",
    body:
      "ES modules and import maps for code, npm's package shape and registries for distribution. What Node did goes elsewhere: work on your machine to a shell script, JavaScript that needs the app's packages or browser APIs to a browser, publishing to udone. Programs written for Node stay Node's.",
    link: { href: `${repo}/discussions/374`, label: "Discussion" },
  },
  {
    name: "Tests where the app runs",
    body:
      "Browser APIs that fakes can only imitate, such as Web Audio, are tested for real. Workers and audio code are hard to test today, so they go unused; a virtual clock over the page, its workers and its audio is meant to change that.",
    link: { href: `${repo}/discussions/383`, label: "Discussion" },
  },
  {
    name: "Grown on a real app",
    body:
      "udone is tried on the frontend of a live product; what it trips on becomes an issue, one each, and is fixed in udone rather than worked around in the app.",
  },
];

// milestones is written by hand, from what the team has decided, not from the
// issue tracker: an item appears here once it is a plan, and moves when the
// plan does.
const milestones: readonly Milestone[] = [
  {
    title: "0.5.0",
    status: "Next release",
    summary:
      "A Vite app moves to udone without a workaround: the layout, the imports and the dev server it already has keep working.",
    items: [
      {
        name: "Moving from Vite",
        body:
          "A guide, and tidy leaving Vite's own packages out. @/ is src/ with nothing to declare; files sit beside the modules that use them, with no public/.",
        link: { href: "/from-vite", label: "Guide" },
      },
      {
        name: "udone check",
        body:
          "The app's type errors, with no Node.js and no tsc, and which browsers support the web features it uses.",
      },
      {
        name: "Style sheets",
        body:
          "A package's sheet imported from a module or @imported from a sheet, and CSS modules.",
      },
      {
        name: "The dev server",
        body:
          "A proxy to the backend, tests beside the modules left out of the app, and the files beside index.html served as they are.",
      },
      {
        name: "Smaller pages",
        body:
          "build writes only what the page refers to, a shorter import map, and from a package that lists many exports only the ones the app uses.",
      },
    ],
  },
  {
    title: "0.6.0",
    status: "In progress",
    summary:
      "Pages as light as a bundler's, more of the ecosystem, and tests that run where the app runs.",
    items: [
      {
        name: "JSR and local packages",
        body:
          "Packages from JSR, and the app's own packages beside it, declared with file:, with their modules, style sheets and assets.",
        link: { href: `${repo}/issues/222`, label: "Issue" },
      },
      {
        name: "udone test",
        body:
          "The app's tests run in a real browser: chrome-headless-shell, which udone fetches and checks, or the one you name.",
        link: { href: `${repo}/issues/259`, label: "Issue" },
      },
      {
        name: "Lighter pages",
        body:
          "build splits the app where it calls import(), keeps only the code of a package the app uses, and joins style sheets into one.",
        link: { href: `${repo}/issues/109`, label: "Issue" },
      },
      {
        name: "Faster dev and build",
        body: "Several compilers at once, and less work when nothing has changed.",
      },
    ],
  },
  {
    title: "After 0.6.0",
    status: "Being designed",
    summary:
      "Node and npm's CLI left out of the rest of a frontend's work too, with package code kept inside the browser's sandbox.",
    items: [
      {
        name: "Releasing packages",
        body:
          "udone release tags a version and makes a GitHub release with an npm-shaped package: ES modules only, with types. The tag is the version, as in Go. Apps use it through github:, its hash pinned in js.lock; npm and JSR are optional targets, chosen by name. Packages are for browser apps and may use the DOM; style sheets ship as they are. No CDN of our own until packages go missing or GitHub's limits bite.",
        link: { href: `${repo}/discussions/375`, label: "Discussion" },
      },
      {
        name: "udone run",
        body:
          "A module that generates code or checks what a browser computes runs in a browser instead of Node, with the app's packages. It writes only the files it returns, after listing them, and reaches the network only when allowed, as in Deno. Quick work on your machine stays with a shell.",
        link: { href: `${repo}/discussions/376`, label: "Discussion" },
      },
      {
        name: "Tests with a virtual clock",
        body:
          "Like Go's synctest: the page, its workers and its audio share one clock that moves only when all of them are idle, so timers and messages between workers test without waiting. Audio steps through OfflineAudioContext. A small typed helper for calling into workers may come with it.",
        link: { href: `${repo}/discussions/383`, label: "Discussion" },
      },
    ],
  },
];

export default function Milestones() {
  return (
    <>
      <p>
        Where udone is going, release by release. The team writes this page by hand from what it has
        decided; the issues and discussions linked from it hold the details.
      </p>

      <h2>Direction</h2>
      <dl class="def-list">
        <For each={direction}>
          {(item) => (
            <>
              <dt>{item.name}</dt>
              <dd>
                {item.body}{" "}
                <Show when={item.link}>
                  {(link) => <a href={link().href}>{link().label}</a>}
                </Show>
              </dd>
            </>
          )}
        </For>
      </dl>

      <For each={milestones}>
        {(milestone) => (
          <>
            <h2>
              {milestone.title} <small>{milestone.status}</small>
            </h2>
            <p>{milestone.summary}</p>
            <dl class="def-list">
              <For each={milestone.items}>
                {(item) => (
                  <>
                    <dt>{item.name}</dt>
                    <dd>
                      {item.body}{" "}
                      <Show when={item.link}>
                        {(link) => <a href={link().href}>{link().label}</a>}
                      </Show>
                    </dd>
                  </>
                )}
              </For>
            </dl>
          </>
        )}
      </For>
    </>
  );
}
