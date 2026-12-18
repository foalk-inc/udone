export function setupCounter(button: HTMLButtonElement) {
  let count = 0;
  const show = () => {
    button.textContent = `count is ${count}`;
  };
  button.addEventListener("click", () => {
    count++;
    show();
  });
  show();
}
