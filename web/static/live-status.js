(() => {
  const log = document.getElementById("message-log");
  const status = document.getElementById("connection-status");
  const error = document.getElementById("connection-error");
  if (!log || !status || !error) return;

  const setStatus = (text) => {
    status.textContent = text;
  };
  const setError = (text) => {
    error.textContent = text;
    error.hidden = text === "";
  };

  log.addEventListener("htmx:sse:before:connection", () => {
    setError("");
    setStatus("Connecting to the live update stream…");
  });
  log.addEventListener("htmx:sse:after:connection", () => {
    setError("");
    setStatus("Connected. Waiting for live messages.");
  });
  log.addEventListener("htmx:sse:close", (event) => {
    const reason = event.detail?.reason;
    setStatus(reason === "ended" ? "The live update stream ended." : "The live update stream closed.");
  });
  log.addEventListener("htmx:sse:error", () => {
    setStatus("Live updates are not connected.");
    setError("Live updates could not connect. Reload the page to try again.");
  });
})();
