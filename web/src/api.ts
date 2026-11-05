import type {
  ApprovalList,
  ApprovalRow,
  CommandRequest,
  ExecutionDetail,
  ExperimentRequest,
  ExperimentResult,
  ForkResult,
  GrantList,
  GrantRow,
  InstructionResult,
  IssueGrantRequest,
  IssuedToken,
  Me,
  RepoEntry,
  RepoList,
  RepoSelectResult,
  RollbackForkResult,
  SearchList,
  SnapshotMomentList,
  TaskDetail,
  TaskRow,
  TokenList,
  TokenRow,
  ToolList,
  VariantList,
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

  /** **选仓库**：列出全部状态目录 + 哪一个当前选中。 */
  repos(): Promise<RepoList> {
    return request<RepoList>("/v1/repos");
  }

  /** **切仓库**。切换失败时后端不改指针，所以调用方拿到的还是原仓库。 */
  selectRepo(name: string): Promise<RepoSelectResult> {
    return request<RepoSelectResult>("/v1/repos/select", {
      method: "POST",
      body: JSON.stringify({ name }),
    });
  }

  /** 登记一个仓库（只登记，不切换）。 */
  addRepo(name: string, path: string, paths: string[] = []): Promise<RepoEntry> {
    return request<RepoEntry>("/v1/repos", {
      method: "POST",
      body: JSON.stringify({ name, path, paths }),
    });
  }

  /** **选时间段**：时间窗里有哪些快照（两端含）。 */
  moments(since?: number, until?: number): Promise<SnapshotMomentList> {
    const params = new URLSearchParams();
    if (since !== undefined) params.set("since", String(since));
    if (until !== undefined) params.set("until", String(until));
    const query = params.toString();
    return request<SnapshotMomentList>(
      `/v1/snapshots${query ? `?${query}` : ""}`,
    );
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

  /**
   * **回滚 = 从这一拍 fork 一条新线**（父线不动）。
   *
   * 请求体只有一个名字：这条路由**不收指令、不收内容**，所以它不可能
   * 变成第二个写入入口。名字为空 = 让服务端起一个带随机后缀的。
   *
   * 非 2xx 一律抛 `ApiError`（`invalid_fork_name` / `not_found` /
   * `fork_open_failed`）——调用方必须把它显示出来，**不能用空结果冒充成功**。
   */
  forkFrom(snapshotId: string, name: string): Promise<RollbackForkResult> {
    return request<RollbackForkResult>(
      `/v1/snapshots/${encodeURIComponent(snapshotId)}/forks`,
      {
        method: "POST",
        body: JSON.stringify({ name: name.trim() }),
      },
    );
  }

  /** **我是谁**：服务端按令牌回答，前端不自称。 */
  me(): Promise<Me> {
    return request<Me>("/v1/me");
  }

  /** 注册表里的能力名（发授权时给下拉框用；只列改世界的）。 */
  tools(): Promise<ToolList> {
    return request<ToolList>("/v1/tools");
  }

  grants(): Promise<GrantList> {
    return request<GrantList>("/v1/grants");
  }

  issueGrant(order: IssueGrantRequest): Promise<GrantRow> {
    return request<GrantRow>("/v1/grants", {
      method: "POST",
      body: JSON.stringify(order),
    });
  }

  revokeGrant(grantId: string): Promise<GrantRow> {
    return request<GrantRow>(
      `/v1/grants/${encodeURIComponent(grantId)}/revoke`,
      { method: "POST", body: "{}" },
    );
  }

  tokens(): Promise<TokenList> {
    return request<TokenList>("/v1/tokens");
  }

  issueToken(order: {
    name: string;
    subject: string;
    hours: number;
  }): Promise<IssuedToken> {
    return request<IssuedToken>("/v1/tokens", {
      method: "POST",
      body: JSON.stringify(order),
    });
  }

  revokeToken(tokenId: string): Promise<TokenRow> {
    return request<TokenRow>(
      `/v1/tokens/${encodeURIComponent(tokenId)}/revoke`,
      { method: "POST", body: "{}" },
    );
  }

  /** **全库检索**：所有曾经存在过的内容，按拍升序回坐标。 */
  search(query: string, limit = 20): Promise<SearchList> {
    return request<SearchList>(
      `/v1/search?q=${encodeURIComponent(query)}&limit=${limit}`,
    );
  }

  /** 待批准队列：`state=open` 是 pending + approved。 */
  approvals(state = "open"): Promise<ApprovalList> {
    return request<ApprovalList>(
      `/v1/approvals?state=${encodeURIComponent(state)}`,
    );
  }

  /**
   * **只问一条**：它现在是不是还在等你决定。
   *
   * 收件箱要回答"我点了之后它怎么样了"，而列表接口只能按状态筛。
   * 这里拉 `state=all` 再按 id 找：单机的队列很短，为了一条详情加一条
   * 后端路由，不值得（能不改就不改）。找不到就是 `null`——**没取到 ≠ 不存在**，
   * 调用方要自己决定怎么说。
   */
  async approval(approvalId: string): Promise<ApprovalRow | null> {
    const listed = await this.approvals("all");
    return listed.approvals.find((row) => row.approval_id === approvalId) ?? null;
  }

  decideApproval(
    approvalId: string,
    decision: "approved" | "denied" | "cancelled" | "revoked",
    comment = "",
  ): Promise<ApprovalRow> {
    return request<ApprovalRow>(
      `/v1/approvals/${encodeURIComponent(approvalId)}/decide`,
      { method: "POST", body: JSON.stringify({ decision, comment }) },
    );
  }

  /** 把批准过的那条指令原样再交一次（成功才消费一次批准）。 */
  resumeApproval(approvalId: string): Promise<InstructionResult> {
    return request<InstructionResult>(
      `/v1/approvals/${encodeURIComponent(approvalId)}/resume`,
      { method: "POST", body: "{}" },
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

  /**
   * **一键跑一场实验**：起点 × 数据集 × 变量。
   *
   * `dataset.kind=history` 省略 `dataset` 就行——父线重放是最常见的用法。
   * `fit` 要给 `rows`（每行一条动作）或 `benchmark`（爬来的题目集）。
   *
   * `variables` 里给的是**变体名**，不是代码。表外的名字后端会 400
   * （`unknown_variant`），因为"任意实现"等于远程代码执行。
   */
  experiment(order: ExperimentRequest): Promise<ExperimentResult> {
    return request<ExperimentResult>("/v1/experiments", {
      method: "POST",
      body: JSON.stringify(order),
    });
  }

  /** **能换什么**：一张写死的变体表，外加每个变体证明什么。 */
  variants(): Promise<VariantList> {
    return request<VariantList>("/v1/experiments/variants");
  }
}
