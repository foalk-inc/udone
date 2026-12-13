import { For } from "solid-js";
import Logo from "./Logo.tsx";

const columns = [
  {
    title: "udone",
    links: [
      { label: "Getting started", href: "https://docs.udone.dev/" },
      { label: "Commands", href: "https://docs.udone.dev/commands" },
      { label: "Plugins", href: "https://docs.udone.dev/plugins" },
    ],
  },
  {
    title: "Resources",
    links: [
      { label: "Design decisions", href: "https://docs.udone.dev/decisions" },
      { label: "Roadmap", href: "https://github.com/foalk-inc/udone/discussions/31" },
      { label: "Playground", href: "https://play.udone.dev/" },
      { label: "Demos", href: "/#demo" },
    ],
  },
  {
    title: "Community",
    links: [
      { label: "GitHub", href: "https://github.com/foalk-inc/udone" },
      { label: "Discussions", href: "https://github.com/foalk-inc/udone/discussions" },
      { label: "Issues", href: "https://github.com/foalk-inc/udone/issues" },
    ],
  },
] as const;

export default function SiteFooter() {
  return (
    <footer class="site-footer">
      <div class="footer-brand">
        <span class="logo">
          <Logo />
        </span>
        <p>
          Open source under the MIT license. This site, the docs, the playground and the demos
          are built with udone.
        </p>
      </div>
      <For each={columns}>
        {(column) => (
          <nav class="footer-column" aria-label={column.title}>
            <p class="footer-title">{column.title}</p>
            <ul>
              <For each={column.links}>
                {(link) => (
                  <li>
                    <a href={link.href}>{link.label}</a>
                  </li>
                )}
              </For>
            </ul>
          </nav>
        )}
      </For>
    </footer>
  );
}
