import type { BlockType } from "../../../shared/api/client";
import type { DragSource } from "../canvas/drag";
import { canAdd } from "../model/model";
import { blockTypes, registry, type PageKind } from "../model/registry";
import type { PageState } from "../model/builder";
import layout from "../Builder.module.css";
import ui from "../../../shared/ui/ui.module.css";
import s from "./Palette.module.css";

/** Список блоков слева: нажать — добавить, перетащить — вставить в место на холсте. */
export function Palette({ ps, page, drag, onAdd }: { ps: PageState; page: PageKind; drag: DragSource; onAdd: (t: BlockType) => void }) {
  return (
    <aside className={layout.panel} aria-labelledby="tools-title">
      <h2 id="tools-title">Блоки</h2>
      <p className={ui.mutedSmall}>Нажмите, чтобы добавить после выбранного блока, или перетащите на холст.</p>
      <ul className={s.palette}>
        {blockTypes
          .filter((t) => !registry[t].pages || registry[t].pages!.includes(page))
          .map((t) => {
            const spec = registry[t];
            const can = canAdd(ps.draft, t, page);
            return (
              <li key={t}>
                <button
                  type="button"
                  className={s.item}
                  draggable={can.ok}
                  disabled={!can.ok}
                  title={can.ok ? spec.description : can.reason}
                  onClick={() => onAdd(t)}
                  onDragStart={(e) => {
                    drag.start({ kind: "new", type: t });
                    e.dataTransfer.setData("text/plain", t);
                    e.dataTransfer.effectAllowed = "copy";
                  }}
                  onDragEnd={drag.clear}
                >
                  <span className={ui.glyph} aria-hidden="true">
                    {spec.glyph}
                  </span>
                  <span>
                    <strong>{spec.title}</strong>
                    <span className={ui.mutedSmall}>{can.ok ? spec.description : can.reason}</span>
                  </span>
                </button>
              </li>
            );
          })}
      </ul>
    </aside>
  );
}
