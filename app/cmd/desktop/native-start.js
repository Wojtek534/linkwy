// @ts-check
// cmd/desktop/native-start.js — exchanges the native window's private fragment for its process cookie.
// Written by: hand.
// Read by: cmd/desktop/backup_folder.go, embedded in the private bootstrap page as an ES module.

const REQUEST_TIMEOUT_MS = 10000; // JT23: startup fails visibly rather than waiting on an unbounded request

/** opens the library after the private cookie is accepted, or explains why startup could not finish
 * @returns {Promise<void>}
 */
export async function startNativeWindow() {
  const access = location.hash.slice(1);
  try {
    history.replaceState(null, "", "/desktop/start");
    if (!access) {
      document.body.textContent = "Open Linkwy from the desktop app.";
      return;
    }
    const response = await fetch("/desktop/start", {
      method: "POST",
      headers: { "X-Linkwy-Native": access },
      credentials: "same-origin",
      redirect: "error",
      signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
    });
    if (!response.ok) {
      document.body.textContent = "Linkwy could not open. Quit and restart the desktop app.";
      return;
    }
    location.replace("/");
  } catch {
    document.body.textContent = "Linkwy could not open. Quit and restart the desktop app.";
  }
}

await startNativeWindow();
