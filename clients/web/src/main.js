import "./styles/base.css";

import { createAppShell } from "./app/shell";

document.addEventListener("DOMContentLoaded", () => {
  const root = document.getElementById("app");
  if (!root) {
    throw new Error("Missing root element with id 'app'");
  }

  root.appendChild(createAppShell());
});
