import type { Block } from "../../../shared/api/client";
import { sameJson } from "./model";

// Документ страницы в том виде, в каком он уходит на сервер. Запрос собирается здесь
// один раз: его отправляет фасад API и его же показывает экран «JSON» конструктора,
// поэтому показанное и отправленное не могут разойтись.

export type PageRequest = { method: "PUT"; path: string; body: { blocks: Block[] } };

/** Запрос сохранения черновика страницы. */
export function pageRequest(pageId: string, blocks: Block[]): PageRequest {
  return { method: "PUT", path: `/v1/site/pages/${pageId}`, body: { blocks } };
}

/** JSON для чтения человеком: отступ в два пробела. */
export function formatJson(value: unknown): string {
  return JSON.stringify(value, null, 2);
}

export type BlockState = "same" | "changed" | "new";

export type BlockRow = { index: number; id: string; type: Block["type"]; state: BlockState };

export type Comparison = {
  rows: BlockRow[]; // блоки черновика в порядке страницы
  removed: Block[]; // есть в сохранённом, нет в черновике
  reordered: boolean; // общие блоки идут в другом порядке
  equal: boolean; // черновик совпадает с сохранённым
};

/** Чем черновик отличается от сохранённого на сервере — по блокам. */
export function compareBlocks(saved: Block[], draft: Block[]): Comparison {
  const before = new Map(saved.map((b) => [b.id, b]));
  const rows = draft.map((b, index): BlockRow => {
    const old = before.get(b.id);
    const state: BlockState = !old ? "new" : sameJson(old, b) ? "same" : "changed";
    return { index, id: b.id, type: b.type, state };
  });
  const now = new Set(draft.map((b) => b.id));
  const removed = saved.filter((b) => !now.has(b.id));
  const common = (list: Block[], other: { has: (id: string) => boolean }) => list.filter((b) => other.has(b.id)).map((b) => b.id).join("\n");
  const reordered = common(saved, now) !== common(draft, before);
  const equal = removed.length === 0 && !reordered && rows.every((r) => r.state === "same");
  return { rows, removed, reordered, equal };
}
