(function () {
  var logEl = document.getElementById("log");
  var sidEl = document.getElementById("sessionId");
  var form = document.getElementById("composer");
  var prompt = document.getElementById("prompt");
  var session = "main";

  function setSession(id) {
    session = id;
    if (sidEl) sidEl.textContent = id;
  }

  async function refresh() {
    var r = await fetch("/api/session?id=" + encodeURIComponent(session));
    var j = await r.json();
    setSession(j.id || session);
    logEl.textContent =
      (j.blocks || [])
        .map(function (b) {
          return b.role + "\t" + b.body;
        })
        .join("\n\n") || "(empty)";
  }

  async function post(op, body) {
    var r = await fetch("/api/session/" + op, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify(body || { id: session }),
    });
    var t = await r.text();
    if (!r.ok) {
      logEl.textContent = "error: " + t;
      return;
    }
    try {
      var j = JSON.parse(t);
      if (j.id) setSession(j.id);
    } catch (e) {}
    await refresh();
  }

  document.querySelectorAll("button[data-op]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var op = btn.getAttribute("data-op");
      if (op === "branch") {
        post("branch", {
          id: session,
          to: session + "_b" + Date.now().toString(36).slice(-4),
        });
      } else if (op === "compact") {
        post("compact", { id: session, keep: 2 });
      } else {
        post("reset", { id: session });
      }
    });
  });

  form.addEventListener("submit", function (ev) {
    ev.preventDefault();
    var text = prompt.value.trim();
    if (!text) return;
    prompt.value = "";
    post("append", { id: session, role: "user", body: text }).then(function () {
      return post("append", {
        id: session,
        role: "assistant",
        body: "(ack) " + text.slice(0, 120),
      });
    });
  });

  refresh().catch(function (e) {
    logEl.textContent = String(e);
  });
})();
