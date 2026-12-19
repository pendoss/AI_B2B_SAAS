import { Button } from "@larek/ui";
import { useEffect, useId, useRef, useState } from "react";
import type { Block, FieldError, ProductListItem } from "../../../shared/api/client";
import { PropField } from "./fields";
import { keyed } from "../../../shared/keys";
import { canRemove, MAX_BLOCKS, scrollTargets } from "../model/model";
import { pageTitles, registry, type Accent, type PageKind } from "../model/registry";
import type { PageState } from "../model/builder";
import fields from "./fields.module.css";
import layout from "../Builder.module.css";
import ui from "../../../shared/ui/ui.module.css";
import s from "./Props.module.css";

type PropsPanelProps = {
  ps: PageState;
  page: PageKind;
  selected?: Block;
  products: ProductListItem[];
  accent: Accent;
  accentError?: string;
  onAccent: (a: Accent) => void;
  onChange: (id: string, key: string, value: unknown) => void;
  onRemove: (id: string) => void;
  onClose: () => void;
};

/** Панель справа: свойства выбранного блока; без выбора — сведения о странице и цвет магазина. */
export function PropsPanel({ ps, page, selected, products, accent, accentError, onAccent, onChange, onRemove, onClose }: PropsPanelProps) {
  return (
    <aside className={layout.panel} aria-labelledby="props-title">
      {selected ? (
        <BlockProps
          key={selected.id}
          block={selected}
          page={page}
          errors={ps.errors.filter((e) => e.blockId === selected.id)}
          products={products}
          targets={scrollTargets(ps.draft, selected.id)}
          onChange={(key, value) => onChange(selected.id, key, value)}
          onRemove={() => onRemove(selected.id)}
          onClose={onClose}
        />
      ) : (
        <PageInfo ps={ps} accent={accent} accentError={accentError} onAccent={onAccent} />
      )}
    </aside>
  );
}

type BlockPropsProps = {
  block: Block;
  page: PageKind;
  errors: FieldError[];
  products: ProductListItem[];
  targets: [string, string][];
  onChange: (key: string, value: unknown) => void;
  onRemove: () => void;
  onClose: () => void;
};

function BlockProps({ block, page, errors, products, targets, onChange, onRemove, onClose }: BlockPropsProps) {
  const spec = registry[block.type];
  const blockErrors = errors.filter((e) => !e.field);
  return (
    <div className={s.form}>
      <div className={s.head}>
        <h2 id="props-title">
          <span aria-hidden="true">{spec.glyph}</span> {spec.title}
        </h2>
        <Button type="button" variant="ghost" size="sm" onClick={onClose}>
          Закрыть
        </Button>
      </div>
      <p className={ui.mutedSmall}>{spec.description}</p>
      {keyed(blockErrors, (e) => e.message).map(([key, e]) => (
        <p key={key} className={ui.errorSmall}>
          {e.message}
        </p>
      ))}
      {spec.fields.map((f) => (
        <PropField
          key={f.key}
          field={f}
          value={block.props[f.key]}
          error={errors.find((e) => e.field === f.key)?.message}
          products={products}
          page={page}
          targets={targets}
          onChange={(v) => onChange(f.key, v)}
        />
      ))}
      {spec.note && <p className={ui.mutedSmall}>{spec.note}</p>}
      {canRemove(block, page) ? (
        <Button type="button" variant="outline" className={ui.dangerText} onClick={onRemove}>
          Удалить блок
        </Button>
      ) : (
        <p className={ui.mutedSmall}>Обязательный блок страницы товара — его нельзя удалить.</p>
      )}
    </div>
  );
}

type PageInfoProps = { ps: PageState; accent: Accent; accentError?: string; onAccent: (a: Accent) => void };

function PageInfo({ ps, accent, accentError, onAccent }: PageInfoProps) {
  const pageErrors = ps.errors.filter((e) => !e.blockId);
  const withErrors = new Set(ps.errors.filter((e) => e.blockId).map((e) => e.blockId)).size;
  return (
    <div className={s.form}>
      <h2 id="props-title">{pageTitles[ps.kind]}</h2>
      <p className={ui.mutedSmall}>
        Блоков: {ps.draft.length} из {MAX_BLOCKS}.{" "}
        {ps.kind === "product" ? "Шаблон применяется к каждому товару, показанному на витрине." : "Главная страница витрины."}
      </p>
      {keyed(pageErrors, (e) => e.message).map(([key, e]) => (
        <p key={key} className={ui.errorSmall}>
          {e.message}
        </p>
      ))}
      {withErrors > 0 && <p className={ui.errorSmall}>Блоков с ошибками: {withErrors}. Они отмечены на холсте.</p>}
      <p>Выберите блок на холсте, чтобы настроить его.</p>
      <AccentPicker accent={accent} error={accentError} onChange={onAccent} />
    </div>
  );
}

/** Пауза перед сохранением цвета: пока тянут ползунок пикера, запросы не уходят. */
const ACCENT_DELAY = 300;

/** Цвет магазина: любой, общий для всех страниц, сохраняется сразу; на витрину — с публикацией. */
function AccentPicker({ accent, error, onChange }: { accent: Accent; error?: string; onChange: (a: Accent) => void }) {
  const id = useId();
  // draft — цвет, пока длится пауза; потом пикер показывает цвет магазина (и откат после ошибки).
  const [draft, setDraft] = useState<string>();
  const pending = useRef<{ timer: number; commit: () => void }>();
  const value = draft ?? accent;
  // Ушли с панели раньше паузы — цвет всё равно сохраняется.
  useEffect(() => () => {
    if (pending.current) (clearTimeout(pending.current.timer), pending.current.commit());
  }, []);
  const pick = (next: string) => {
    setDraft(next);
    if (pending.current) clearTimeout(pending.current.timer);
    const commit = () => ((pending.current = undefined), setDraft(undefined), onChange(next));
    pending.current = { timer: window.setTimeout(commit, ACCENT_DELAY), commit };
  };
  return (
    <fieldset className={fields.prop} aria-describedby={`${id}-hint${error ? ` ${id}-err` : ""}`}>
      <legend>Цвет магазина</legend>
      <label className={s.swatch}>
        <input type="color" value={value} onChange={(e) => pick(e.target.value)} aria-label="Выбрать цвет" />
        <code>{value}</code>
      </label>
      <p className={ui.mutedSmall} id={`${id}-hint`}>
        Появится на витрине после публикации
      </p>
      {error && (
        <p className={ui.errorSmall} id={`${id}-err`} role="alert">
          {error}
        </p>
      )}
    </fieldset>
  );
}
