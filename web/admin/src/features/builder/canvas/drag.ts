import type { BlockType } from "../../../shared/api/client";

// Что сейчас перетаскивают по конструктору. dataTransfer не читается в dragover,
// поэтому перетаскиваемое хранится здесь. Объект создаёт экран конструктора и передаёт
// списку блоков и холсту через props — общего состояния на уровне модуля нет.

export type Drag = { kind: "new"; type: BlockType } | { kind: "move"; id: string };

export type DragSource = {
  start: (d: Drag) => void;
  /** Что тащат сейчас, без сброса (для dragover). */
  peek: () => Drag | undefined;
  /** Забрать при отпускании: после этого источник пуст. */
  take: () => Drag | undefined;
  clear: () => void;
};

export function createDragSource(): DragSource {
  let current: Drag | undefined;
  return {
    start: (d) => {
      current = d;
    },
    peek: () => current,
    take: () => {
      const d = current;
      current = undefined;
      return d;
    },
    clear: () => {
      current = undefined;
    },
  };
}
