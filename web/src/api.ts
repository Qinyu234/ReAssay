import type {
  Instruction,
  InstructionResult,
  ViewState,
} from "./types.js";

const token =
  document.querySelector<HTMLMetaElement>('meta[name="reassay-token"]')
    ?.content ?? "";

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${token}`);
  if (init.body !== undefined) headers.set("Content-Type", "application/json");
  const response = await fetch(path, { ...init, headers });
  if (!response.ok) {
    let code = "http_error";
    let message = `${response.status} ${response.statusText}`;
    try {
      const payload = (await response.json()) as {
        error?: { code?: string; message?: string };
      };
      code = payload.error?.code ?? code;
      message = payload.error?.message ?? message;
    } catch {
      /* 非 JSON 错误体，保留状态码 */
    }
    throw new ApiError(response.status, code, message);
  }
  return (await response.json()) as T;
}

export class Api {
  view(facts = 50): Promise<ViewState> {
    return request<ViewState>(`/v1/view?facts=${facts}`);
  }

  submit(instruction: Instruction): Promise<InstructionResult> {
    return request<InstructionResult>("/v1/instructions", {
      method: "POST",
      body: JSON.stringify(instruction),
    });
  }

  checkpoint(message = "web"): Promise<{ commit: string | null }> {
    return request<{ commit: string | null }>("/v1/checkpoints", {
      method: "POST",
      body: JSON.stringify({ message }),
    });
  }
}
