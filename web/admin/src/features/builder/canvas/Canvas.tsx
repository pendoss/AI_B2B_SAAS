import { Button, Combobox, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@larek/ui";
import { useState, type CSSProperties, type ReactNode } from "react";
import { Page, type Frame } from "../../../../blocks";
import { cx } from "../../../../blocks/props";
import type { Block, BlockType, FieldError, ProductListItem } from "../../../shared/api/client";
import type { DragSource } from "./drag";
import { canAdd, canRemove } from "../model/model";
import { previewBlock, type Device, type Note, type PreviewData } from "./preview";
import { blockTypes, pageTitles, registry, type PageKind } from "../model/registry";
import type { PageState } from "../model/builder";
import { useFit } from "./fit";
import s from "./Canvas.module.css";
import ui from "../../../shared/ui/ui.module.css";

type CanvasProps = {
  ps: PageState;
  page: PageKind;
  data: PreviewData;
  products: ProductListItem[];
  /** Показать шаблон на примере другого товара */
  onSample: (id: string) => void;
  drag: DragSource;
  selectedId?: string;
  onDrop: (at: number) => void;
  onInsert: (t: BlockType, at: number) => void;
  onSelect: (id: string) => void;
  onMove: (id: string, at: number) => void;
  onRemove: (id: string) => void;
};

/** Ширина страницы: компьютер — наибольшая ширина витрины (72rem и поля), дальше растут только поля окна. */
const widths: Record<Device, number> = { desktop: 1184, mobile: 390 };

/** Холст: страница витрины, а поверх неё — места для вставки и инструменты выбранного блока. */
export function Canvas({ ps, page, data, products, onSample, drag, selectedId, onDrop, onInsert, onSelect, onMove, onRemove }: CanvasProps) {
  const { ref, zoom } = useFit(widths[data.device]);
  const previews = ps.draft.map((b) => previewBlock(b, data));
  const slot = (at: number) => <Slot at={at} ps={ps} page={page} drag={drag} onDrop={onDrop} onAdd={(t) => onInsert(t, at)} />;

  const frame: Frame = ({ id }, attrs, content) => {
    const index = ps.draft.findIndex((b) => b.id === id);
    const block = ps.draft[index];
    return (
      <CanvasBlock
        attrs={attrs}
        block={block}
        note={previews[index].note}
        index={index}
        count={ps.draft.length}
        selected={id === selectedId}
        removable={canRemove(block, page)}
        errors={ps.errors.filter((e) => e.blockId === id)}
        drag={drag}
        slot={slot(index)}
        onSelect={() => onSelect(id)}
        onMove={(at) => onMove(id, at)}
        onRemove={() => onRemove(id)}
      >
        {content}
      </CanvasBlock>
    );
  };

  return (
    <section className={s.wrap} id="canvas" tabIndex={-1} aria-label={`Холст: ${pageTitles[page]}`}>
      {page === "product" && (
        <div className={cx(ui.mutedSmall, s.hint)}>
          {data.resolved?.noProducts ? (
            "Шаблон для всех товаров. На витрине пока нет товаров — отметьте «На витрине», и здесь будет товар с его фото, отзывами и рейтингом."
          ) : (
            <>
              <span>Шаблон для всех товаров. Для примера:</span>
              <Combobox
                className={s.sample}
                aria-label="Товар для примера"
                placeholder="Выберите товар"
                searchPlaceholder="Название, артикул или nmID"
                options={products.filter((p) => p.visible && p.status === "active").map((p) => ({ value: p.id, label: p.title, keywords: [String(p.nmId), p.vendorCode ?? ""] }))}
                value={data.sample?.id ?? null}
                onValueChange={(id) => id && onSample(id)}
              />
            </>
          )}
        </div>
      )}
      <div ref={ref}>
        <div className={s.canvas} data-device={data.device} style={{ width: widths[data.device], "--zoom": zoom } as CSSProperties}>
          {ps.draft.length === 0 && <p className={cx(ui.muted, s.empty)}>Страница пустая — добавьте блоки слева.</p>}
          <Page blocks={previews.map((p) => p.block)} theme={{ accent: data.accent }} base="" frame={frame} />
          {slot(ps.draft.length)}
        </div>
      </div>
    </section>
  );
}

type SlotProps = { at: number; ps: PageState; page: PageKind; drag: DragSource; onDrop: (at: number) => void; onAdd: (t: BlockType) => void };

function Slot({ at, ps, page, drag, onDrop, onAdd }: SlotProps) {
  const [over, setOver] = useState(false);
  const allowed = blockTypes.filter((t) => canAdd(ps.draft, t, page).ok);
  return (
    <div
      className={cx(s.slot, over && s.over)}
      data-chrome
      onClick={(e) => e.stopPropagation()} // место вставки — внутри обёртки блока, но блок не выбирает
      onDragOver={(e) => {
        const d = drag.peek();
        if (!d) return;
        e.preventDefault();
        e.dataTransfer.dropEffect = d.kind === "new" ? "copy" : "move";
        setOver(true);
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setOver(false);
        onDrop(at);
      }}
    >
      {allowed.length > 0 && (
        <DropdownMenu modal={false}>
          <DropdownMenuTrigger className={s.add} aria-label={`Вставить блок на место ${at + 1}`}>
            +
          </DropdownMenuTrigger>
          <DropdownMenuContent>
            {allowed.map((t) => (
              <DropdownMenuItem key={t} onSelect={() => onAdd(t)}>
                <span className={ui.glyph} aria-hidden="true">
                  {registry[t].glyph}
                </span>
                {registry[t].title}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </div>
  );
}

type CanvasBlockProps = {
  attrs: { id: string; className: string };
  block: Block;
  note: Note;
  index: number;
  count: number;
  selected: boolean;
  removable: boolean;
  errors: FieldError[];
  drag: DragSource;
  slot: ReactNode;
  onSelect: () => void;
  onMove: (at: number) => void;
  onRemove: () => void;
  children: ReactNode;
};

/** Обёртка блока на странице: рамка, подпись и кнопки — поверх; сам блок (children) неактивен, клик выбирает его. */
function CanvasBlock({ attrs, block, note, index, count, selected, removable, errors, drag, slot, onSelect, onMove, onRemove, children }: CanvasBlockProps) {
  const spec = registry[block.type];
  return (
    <div
      {...attrs}
      className={cx(attrs.className, s.block, selected && s.selected, errors.length > 0 && s.hasErrors)}
      draggable
      onDragStart={(e) => {
        drag.start({ kind: "move", id: block.id });
        e.dataTransfer.setData("text/plain", block.id);
        e.dataTransfer.effectAllowed = "move";
      }}
      onDragEnd={drag.clear}
      onClick={onSelect}
    >
      {slot}
      <div className={s.head} data-chrome>
        <button type="button" className={s.label} id={`label-${block.id}`} aria-pressed={selected} onClick={onSelect}>
          {spec.glyph} {spec.title}
          {errors.length > 0 && <span> · ошибка</span>}
        </button>
        {selected && (
          <div className={s.tools} onClick={(e) => e.stopPropagation()}>
            <Button type="button" variant="outline" size="icon-sm" aria-label="Выше" disabled={index === 0} onClick={() => onMove(index - 1)}>
              ↑
            </Button>
            <Button type="button" variant="outline" size="icon-sm" aria-label="Ниже" disabled={index === count - 1} onClick={() => onMove(index + 2)}>
              ↓
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon-sm"
              aria-label="Удалить блок"
              disabled={!removable}
              title={removable ? undefined : "Обязательный блок страницы"}
              onClick={onRemove}
            >
              ✕
            </Button>
          </div>
        )}
      </div>
      {children && (
        <div className={note.hidden && s.ghost} aria-hidden="true" {...{ inert: "" }} /* React 18 не знает inert, но передаёт */>
          {children}
        </div>
      )}
      {note.hidden && (
        <p className={s.note} data-chrome>
          На витрине блока не будет: {note.hidden}
        </p>
      )}
      {note.tag && (
        <p className={children ? s.tag : s.waiting} data-chrome>
          {note.tag}
        </p>
      )}
    </div>
  );
}
