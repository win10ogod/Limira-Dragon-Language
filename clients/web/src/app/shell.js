export function createAppShell() {
  const container = document.createElement("div");
  container.className = "retroterm-shell";

  const heading = document.createElement("h1");
  heading.textContent = "RetroTerm Chat";

  const subtitle = document.createElement("p");
  subtitle.textContent = "Web client scaffold in progress.";

  container.appendChild(heading);
  container.appendChild(subtitle);

  return container;
}
