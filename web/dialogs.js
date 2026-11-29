import { asApiError } from "./api.js";
import { el } from "./dom.js";
import { capture, restore } from "./focus.js";
import { state } from "./state.js";
let fieldCounter = 0;
function styleDialog(dialog) {
    dialog.style.setProperty("background", "var(--panel)");
    dialog.style.setProperty("color", "var(--text)");
    dialog.style.setProperty("border", "1px solid var(--line-strong)");
    dialog.style.setProperty("border-radius", "var(--r-lg)");
    dialog.style.setProperty("padding", "12px");
    dialog.style.setProperty("width", "100%");
    dialog.style.setProperty("max-width", "min(520px, calc(100vw - 24px))");
}
function actions(host, cancel, submit) {
    const row = el("div", "composer-actions");
    row.appendChild(cancel);
    row.appendChild(submit);
    host.appendChild(row);
}
function errorText(value) {
    const error = asApiError(value);
    return `[!] ${error.message} [${error.code}]`;
}
function focusFailure(controls, feedback) {
    const invalid = Object.values(controls).find((control) => !control.checkValidity());
    if (invalid) {
        invalid.focus();
        return;
    }
    feedback.tabIndex = -1;
    feedback.focus();
}
export function openForm(title, fields, submitLabel, handler) {
    const invoker = capture();
    const dialog = el("dialog");
    styleDialog(dialog);
    const titleID = `ra-dialog-title-${++fieldCounter}`;
    dialog.setAttribute("aria-labelledby", titleID);
    const form = el("form");
    const heading = el("h2", "", title);
    heading.id = titleID;
    form.appendChild(heading);
    const controls = {};
    const focusTarget = { node: null };
    fields.forEach((field) => {
        const id = `ra-field-${++fieldCounter}`;
        const label = el("label", "field");
        label.htmlFor = id;
        label.appendChild(el("span", "", field.label));
        let control;
        if (field.type === "textarea") {
            const textarea = document.createElement("textarea");
            textarea.rows = 3;
            control = textarea;
        }
        else if (field.type === "select") {
            const select = document.createElement("select");
            (field.options || []).forEach((option) => {
                const value = typeof option === "string" ? option : option.value;
                const text = typeof option === "string" ? option : option.label;
                const item = el("option", "", text);
                item.value = value;
                select.appendChild(item);
            });
            control = select;
        }
        else {
            const input = document.createElement("input");
            input.type = field.type === "number" ? "number" : "text";
            control = input;
        }
        control.id = id;
        control.name = field.name;
        control.value = field.value || "";
        if (field.placeholder && !(control instanceof HTMLSelectElement)) {
            control.placeholder = field.placeholder;
        }
        if (field.min !== undefined) {
            control.setAttribute("min", String(field.min));
        }
        if (field.max !== undefined) {
            control.setAttribute("max", String(field.max));
        }
        if (field.step !== undefined) {
            control.setAttribute("step", String(field.step));
        }
        if (field.maxLength !== undefined && (control instanceof HTMLInputElement || control instanceof HTMLTextAreaElement)) {
            control.maxLength = field.maxLength;
        }
        control.required = field.required === true;
        controls[field.name] = control;
        label.appendChild(control);
        form.appendChild(label);
        focusTarget.node = focusTarget.node || control;
    });
    const feedback = el("p", "composer-note");
    feedback.setAttribute("role", "status");
    feedback.setAttribute("aria-live", "polite");
    form.appendChild(feedback);
    const cancel = el("button", "btn", "Cancel");
    cancel.type = "button";
    const submit = el("button", "btn btn-primary", submitLabel);
    submit.type = "submit";
    actions(form, cancel, submit);
    dialog.appendChild(form);
    let pending = false;
    const explainPending = () => {
        feedback.textContent = "Mutation pending. Closing does not cancel it; wait for the authoritative result.";
        feedback.tabIndex = -1;
        feedback.focus();
    };
    cancel.addEventListener("click", () => {
        if (pending) {
            explainPending();
            return;
        }
        dialog.close();
    });
    dialog.addEventListener("cancel", (event) => {
        if (pending) {
            event.preventDefault();
            explainPending();
        }
    });
    dialog.addEventListener("close", () => {
        restore(invoker);
        dialog.remove();
    });
    form.addEventListener("submit", (event) => {
        event.preventDefault();
        if (pending) {
            return;
        }
        const values = {};
        Object.keys(controls).forEach((key) => {
            values[key] = controls[key].value;
        });
        pending = true;
        submit.disabled = true;
        Object.values(controls).forEach((control) => {
            control.disabled = true;
        });
        feedback.textContent = "[·] Working… Closing does not cancel the mutation.";
        Promise.resolve().then(() => handler(values)).then((result) => {
            if (result === "blocked") {
                feedback.textContent = "Outcome unknown. Retry remains blocked; closing does not cancel or resolve the mutation.";
                explainPending();
                return;
            }
            if (result === false) {
                pending = false;
                submit.disabled = false;
                Object.values(controls).forEach((control) => {
                    control.disabled = false;
                });
                feedback.textContent = state.error ? errorText(state.error) : "Request not completed. Review the error region.";
                focusFailure(controls, feedback);
                return;
            }
            if (dialog.isConnected) {
                dialog.close();
            }
        }).catch((error) => {
            pending = false;
            submit.disabled = false;
            Object.values(controls).forEach((control) => {
                control.disabled = false;
            });
            feedback.textContent = errorText(error);
            focusFailure(controls, feedback);
        });
    });
    document.body.appendChild(dialog);
    dialog.showModal();
    focusTarget.node?.focus();
    return dialog;
}
export function confirm(title, message, label) {
    const invoker = capture();
    const dialog = el("dialog");
    styleDialog(dialog);
    const titleID = `ra-confirm-title-${++fieldCounter}`;
    const messageID = `ra-confirm-message-${++fieldCounter}`;
    dialog.setAttribute("aria-labelledby", titleID);
    dialog.setAttribute("aria-describedby", messageID);
    const heading = el("h2", "", title);
    heading.id = titleID;
    dialog.appendChild(heading);
    const description = el("p", "", message);
    description.id = messageID;
    dialog.appendChild(description);
    const cancel = el("button", "btn", "Cancel");
    cancel.type = "button";
    const accept = el("button", "btn btn-danger", label);
    accept.type = "button";
    actions(dialog, cancel, accept);
    document.body.appendChild(dialog);
    return new Promise((resolve) => {
        let settled = false;
        const finish = (value) => {
            if (settled) {
                return;
            }
            settled = true;
            resolve(value);
            dialog.close();
        };
        cancel.addEventListener("click", () => finish(false));
        accept.addEventListener("click", () => finish(true));
        dialog.addEventListener("cancel", () => finish(false));
        dialog.addEventListener("close", () => {
            finish(false);
            restore(invoker);
            dialog.remove();
        });
        dialog.showModal();
        cancel.focus();
    });
}
