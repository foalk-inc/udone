import { For } from "solid-js";
import Icon from "./Icon.tsx";
import type { IconName } from "./Icon.tsx";

export type Feature = { icon: IconName; title: string; body: string };

// FeatureGrid lists features beside their icons, three to a row on wide
// screens: open on the page, or each in a card.
export default function FeatureGrid(props: { items: readonly Feature[]; cards?: boolean }) {
  return (
    <ul class="features">
      <For each={props.items}>
        {(feature) => (
          <li class={{ feature: true, card: props.cards }}>
            <Icon name={feature.icon} />
            <h3>{feature.title}</h3>
            <p>{feature.body}</p>
          </li>
        )}
      </For>
    </ul>
  );
}
