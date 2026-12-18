import { css, html, LitElement } from "lit";
import { customElement, property } from "lit/decorators.js";
import litLogo from "./assets/lit.svg";

// The decorators are TC39's, which udone compiles: a reactive property is an
// accessor. udone reads no tsconfig.json, so experimentalDecorators, which
// create-vite's Lit template sets, does not apply.
@customElement("my-counter")
export class MyCounter extends LitElement {
  @property({ type: Number })
  accessor count = 0;

  override render() {
    return html`
      <img src=${litLogo} alt="Lit logo" width="64" height="80" />
      <slot></slot>
      <button type="button" part="button" @click=${this.#increment}>
        count is ${this.count}
      </button>
      <p>Edit <code>src/my-counter.ts</code> and save: the page reloads.</p>
    `;
  }

  #increment() {
    this.count++;
  }

  static override styles = css`
    :host {
      display: grid;
      justify-items: center;
      gap: 1rem;
      padding: 2rem;
      text-align: center;
    }
    button {
      font: inherit;
      padding: 0.5rem 1rem;
      border: 1px solid currentColor;
      border-radius: 0.5rem;
      background: transparent;
      color: inherit;
      cursor: pointer;
    }
    p {
      margin: 0;
      color: var(--dim);
    }
  `;
}

declare global {
  interface HTMLElementTagNameMap {
    "my-counter": MyCounter;
  }
}
