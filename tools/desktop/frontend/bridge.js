window.Ra = {
  call(method, ...args) {
    const status = document.getElementById("status");
    status.textContent = "calling " + method + " ...";
    const fn = window.go && window.go.main && window.go.main.App && window.go.main.App[method];
    if (typeof fn !== "function") {
      status.textContent = "binding not ready: " + method;
      return;
    }
    Promise.resolve(fn(...args))
      .then((out) => { status.textContent = String(out); })
      .catch((err) => { status.textContent = "error: " + err; });
  },
};
