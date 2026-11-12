/* Reassay UI — Assay scrub + Edit/Brief glue. English chrome. */
(function () {
  function $(id) {
    return document.getElementById(id);
  }

  async function getJson(url) {
    const r = await fetch(url);
    if (!r.ok) throw new Error(url + " " + r.status);
    return r.json();
  }

  var scrubSeqs = [];
  var scrubIdx = -1;

  async function loadWorld(through) {
    var el = $("worldView");
    if (!el) return;
    try {
      var url = "/api/world" + (through != null ? "?through=" + through : "");
      var j = await getJson(url);
      if (!(j.files || []).length) {
        el.textContent = "(empty world)";
        return;
      }
      el.textContent = (j.files || [])
        .map(function (f) {
          return f.path + "\t" + f.bytes + " B";
        })
        .join("\n");
    } catch (e) {
      el.textContent = String(e);
    }
  }

  function setScrubIdx(i) {
    if (!scrubSeqs.length) {
      scrubIdx = -1;
      if ($("scrubPos")) $("scrubPos").textContent = "no instructions";
      loadWorld(null);
      return;
    }
    scrubIdx = Math.max(0, Math.min(i, scrubSeqs.length - 1));
    var seq = scrubSeqs[scrubIdx];
    if ($("scrubPos")) {
      $("scrubPos").textContent =
        "at " + (scrubIdx + 1) + "/" + scrubSeqs.length + " · seq " + seq;
    }
    document.querySelectorAll("#stepList .chain-item").forEach(function (a, n) {
      if (n === scrubIdx) a.classList.add("on");
      else a.classList.remove("on");
    });
    loadWorld(seq);
  }

  async function loadScrub() {
    var list = $("stepList");
    if (!list) return;
    try {
      var j = await getJson("/api/log");
      scrubSeqs = (j.records || [])
        .filter(function (r) {
          return r.instruction;
        })
        .map(function (r) {
          return r.seq;
        });
      list.innerHTML = "";
      (j.records || []).forEach(function (r) {
        if (!r.instruction) return;
        var a = document.createElement("a");
        a.href = "#";
        a.className = "chain-item";
        a.innerHTML =
          '<span class="chain-ord">' +
          r.seq +
          '</span><span class="chain-id">' +
          (r.summary || "").slice(0, 48) +
          "</span>";
        a.onclick = function (ev) {
          ev.preventDefault();
          setScrubIdx(scrubSeqs.indexOf(r.seq));
        };
        list.appendChild(a);
      });
      setScrubIdx(scrubSeqs.length - 1);
    } catch (e) {
      list.textContent = String(e);
    }
    var prev = $("btnPrev");
    var next = $("btnNext");
    if (prev)
      prev.onclick = function () {
        setScrubIdx(scrubIdx - 1);
      };
    if (next)
      next.onclick = function () {
        setScrubIdx(scrubIdx + 1);
      };
  }

  async function loadAssayMeta() {
    var euler = $("eulerStatus");
    var catalog = $("catalog");
    if (euler) {
      try {
        euler.textContent = JSON.stringify(await getJson("/api/euler6"), null, 2);
      } catch (e) {
        euler.textContent = String(e);
      }
    }
    if (catalog) {
      try {
        var j = await getJson("/api/catalog?limit=8");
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
    var planEl = $("dispatchPlan");
    var cd = $("countdown");
    if (!planEl) return;
    var timer = null;

    async function plan(pref) {
      var j = await getJson("/api/dispatch?pref=" + pref);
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
    if (bS)
      bS.onclick = function () {
        plan("speed");
      };
    if (bB)
      bB.onclick = function () {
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

  if ($("stepList") || $("worldView")) {
    loadScrub();
    loadAssayMeta();
  } else if ($("eulerStatus") || $("catalog")) {
    loadAssayMeta();
  }
  if ($("health")) loadBrief();
  loadEdit();
})();
