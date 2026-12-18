export function setupCounter(button: HTMLButtonElement) {
  let count = 0;
  const show = () => {
    button.textContent = `count: ${count}`;
  };
  button.addEventListener("click", () => {
    count++;
    show();
  });
  show();
}
