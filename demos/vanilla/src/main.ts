import typescriptLogo from "./assets/typescript.svg";
import { setupCounter } from "./counter.ts";

document.querySelector<HTMLElement>("#root")!.innerHTML = `
  <img src="${typescriptLogo}" alt="TypeScript logo" width="64" height="64" />
  <h1>udone + TypeScript</h1>
  <button id="counter" type="button"></button>
  <p>Edit <code>src/main.ts</code> and save: the page reloads.</p>
`.trim();

setupCounter(document.querySelector<HTMLButtonElement>("#counter")!);
