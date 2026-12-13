import { For } from "solid-js";
import Icon from "./Icon.tsx";
import type { IconName } from "./Icon.tsx";

export type Feature = { icon: IconName; title: string; body: string };

// FeatureGrid lays out feature cards, three to a row on wide screens.
export default function FeatureGrid(props: { items: readonly Feature[] }) {
  return (
    <ul class="features">
      <For each={props.items}>
        {(feature) => (
          <li class="feature">
            <Icon name={feature.icon} />
            <h3>{feature.title}</h3>
            <p>{feature.body}</p>
          </li>
        )}
      </For>
    </ul>
  );
}
