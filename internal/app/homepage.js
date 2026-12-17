const button = document.querySelector("#get-reason");
const reason = document.querySelector("#reason");
const label = document.querySelector("#reason-label");
const reasonID = document.querySelector("#reason-id");
const status = document.querySelector("#reason-status");

button.hidden = false;
button.addEventListener("click", async () => {
  if (button.getAttribute("aria-disabled") === "true") {
    return;
  }

  button.setAttribute("aria-disabled", "true");
  status.textContent = "Getting a reason…";

  try {
    const response = await fetch("/", {
      headers: { Accept: "application/json" },
      cache: "no-store",
      signal: AbortSignal.timeout(8000),
    });

    if (response.status === 429) {
      status.textContent = "Too many requests. Wait a moment and try again.";
      return;
    }

    const result = await response.json();
    if (response.status === 400 && result?.message === "No data") {
      status.textContent = "No reasons available. Try again later.";
      return;
    }
    if (!response.ok) {
      status.textContent = "Could not get a reason. Try again.";
      return;
    }

    const text = result?.data?.reason;
    if (typeof text !== "string" || !text.trim()) {
      status.textContent = "No reasons available. Try again later.";
      return;
    }

    label.textContent = "Random reason";
    reasonID.textContent = "";
    if (Number.isInteger(result.data.id)) {
      reasonID.textContent = `No. ${String(result.data.id).padStart(4, "0")}`;
    }
    reason.textContent = text;
    reason.classList.toggle("long", text.length > 80);
    status.textContent = "";
  } catch {
    status.textContent = "Could not get a reason. Try again.";
  } finally {
    button.removeAttribute("aria-disabled");
  }
});
