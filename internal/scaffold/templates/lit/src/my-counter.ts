import { css, html, LitElement } from "lit";
import { customElement, property } from "lit/decorators.js";

// TC39 decorators: a reactive property is an accessor.
@customElement("my-counter")
export class MyCounter extends LitElement {
  @property()
  accessor heading = "";

  @property({ type: Number })
  accessor count = 0;

  override render() {
    return html`
      <h1>${this.heading}</h1>
      <button type="button" @click=${() => this.count++}>count: ${this.count}</button>
    `;
  }

  static override styles = css`
    :host { font-family: system-ui; color: #243b8f; }
  `;
}

declare global {
  interface HTMLElementTagNameMap {
    "my-counter": MyCounter;
  }
}
