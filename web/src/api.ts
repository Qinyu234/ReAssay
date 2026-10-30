import type {
  CommandRequest,
  ExecutionDetail,
  ForkResult,
  InstructionResult,
  TaskDetail,
  TaskRow,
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

async function errorOf(response: Response): Promise<ApiError> {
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
  return new ApiError(response.status, code, message);
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${token}`);
  if (init.body !== undefined) headers.set("Content-Type", "application/json");
  const response = await fetch(path, { ...init, headers });
  if (!response.ok) throw await errorOf(response);
  return (await response.json()) as T;
}

function encodePath(path: string): string {
  return path
    .split("/")
    .filter((segment) => segment !== "")
    .map(encodeURIComponent)
    .join("/");
}

export class Api {
  view(facts = 50): Promise<ViewState> {
    return request<ViewState>(`/v1/view?facts=${facts}`);
  }

  /** **唯一一条写入入口**：`{ user_id, command }` 进，一条结果出。 */
  submit(order: CommandRequest): Promise<InstructionResult> {
    return request<InstructionResult>("/v1/commands", {
      method: "POST",
      body: JSON.stringify(order),
    });
  }

  checkpoint(message = "web"): Promise<{ commit: string | null }> {
    return request<{ commit: string | null }>("/v1/checkpoints", {
      method: "POST",
      body: JSON.stringify({ message }),
    });
  }

  createTask(name: string): Promise<TaskRow> {
    return request<TaskRow>("/v1/tasks", {
      method: "POST",
      body: JSON.stringify({ name }),
    });
  }

  task(taskId: string): Promise<TaskDetail> {
    return request<TaskDetail>(`/v1/tasks/${encodeURIComponent(taskId)}`);
  }

  async execution(executionId: string): Promise<ExecutionDetail> {
    const payload = await request<{ execution: ExecutionDetail }>(
      `/v1/executions/${encodeURIComponent(executionId)}`,
    );
    return payload.execution;
  }

  fork(snapshotId: string, name?: string): Promise<ForkResult> {
    return request<ForkResult>(
      `/v1/snapshots/${encodeURIComponent(snapshotId)}/forks`,
      {
        method: "POST",
        body: JSON.stringify(name === undefined ? {} : { name }),
      },
    );
  }

  async file(snapshot: string, path: string): Promise<string> {
    const response = await fetch(
      `/v1/snapshots/${encodeURIComponent(snapshot)}/files/${encodePath(path)}`,
      { headers: { Authorization: `Bearer ${token}` } },
    );
    if (!response.ok) throw await errorOf(response);
    return await response.text();
  }
}
