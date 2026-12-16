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
          "udone release tags a version and makes a GitHub release with an npm-shaped package; apps use it through github:, and npm and JSR are optional targets.",
        link: { href: `${repo}/discussions/375`, label: "Discussion" },
      },
      {
        name: "udone run",
        body:
          "A code generator or check runs in a browser instead of Node, writing only the files it returns, with no network unless allowed.",
        link: { href: `${repo}/discussions/376`, label: "Discussion" },
      },
      {
        name: "Tests with a virtual clock",
        body:
          "Like Go's synctest: the page, its workers and its audio share one clock that moves only when all of them are idle.",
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
