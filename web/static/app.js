/* Reassay UI — thin fetch glue to reassay-model ui server. English chrome. */
(function () {
  function $(id) {
    return document.getElementById(id);
  }

  async function getJson(url) {
    const r = await fetch(url);
    if (!r.ok) throw new Error(url + " " + r.status);
    return r.json();
  }

  async function loadAssay() {
    const euler = $("eulerStatus");
    const catalog = $("catalog");
    if (euler) {
      try {
        const j = await getJson("/api/euler6");
        euler.textContent = JSON.stringify(j, null, 2);
      } catch (e) {
        euler.textContent = String(e);
      }
    }
    if (catalog) {
      try {
        const j = await getJson("/api/catalog?limit=12");
        catalog.textContent = (j.rates || [])
          .map(function (r) {
            return r.id + "\tin=" + r.input + "\tout=" + r.output;
          })
          .join("\n");
      } catch (e) {
        catalog.textContent = String(e);
      }
    }
    wireDispatch();
  }

  function wireDispatch() {
    const planEl = $("dispatchPlan");
    const cd = $("countdown");
    if (!planEl) return;
    let timer = null;

    async function plan(pref) {
      const j = await getJson("/api/dispatch?pref=" + pref);
      planEl.textContent = JSON.stringify(j, null, 2);
      if (timer) clearInterval(timer);
      if (!cd) return;
      if (pref !== "batch" || !j.wait_ms) {
        cd.textContent = "ready";
        return;
      }
      var left = j.wait_ms;
      cd.textContent = "batch wait " + left + " ms";
      timer = setInterval(function () {
        left -= 100;
        if (left <= 0) {
          clearInterval(timer);
          cd.textContent = "window closed → realtime";
        } else {
          cd.textContent = "batch wait " + left + " ms";
        }
      }, 100);
    }

    var bS = $("btnSpeed");
    var bB = $("btnBatch");
    if (bS) bS.onclick = function () {
      plan("speed");
    };
    if (bB) bB.onclick = function () {
      plan("batch");
    };
  }

  async function loadBrief() {
    var h = $("health");
    if (!h) return;
    try {
      h.textContent = JSON.stringify(await getJson("/api/health"), null, 2);
    } catch (e) {
      h.textContent = String(e);
    }
  }

  function loadEdit() {
    var btn = $("btnParse");
    if (!btn) return;
    btn.onclick = async function () {
      var out = $("parseOut");
      var body = ($("script") || {}).value || "";
      try {
        var r = await fetch("/api/parse", {
          method: "POST",
          headers: { "content-type": "text/plain" },
          body: body,
        });
        out.textContent = await r.text();
      } catch (e) {
        out.textContent = String(e);
      }
    };
  }

  if ($("eulerStatus") || $("catalog")) loadAssay();
  if ($("health")) loadBrief();
  loadEdit();
})();
