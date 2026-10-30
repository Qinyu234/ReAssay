/**
 * **前端唯一的输出**：把限定操作解析成指令文本。
 *
 * 这里只拼 `write <path> "<content>"`，不送快照、不送基线、不送来源——
 * 那三样都是**后端的判定输入**，不是前端的输入（06 §1）。
 */
export function buildCommand(target: string, data: string): string {
  if (data.includes('"')) {
    throw new Error("内容里含有双引号：请先替换成别的引号再写入。");
  }
  return `write ${target} "${data}"`;
}
