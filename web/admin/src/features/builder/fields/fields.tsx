import { Button, Checkbox, Input, Label, RadioGroup, RadioGroupItem, Select, SelectContent, SelectItem, SelectTrigger, SelectValue, Textarea, buttonVariants } from "@larek/ui";
import { useEffect, useId, useState, type ReactNode } from "react";
import { adminApi } from "../../../shared/api/admin";
import type { ProductListItem } from "../../../shared/api/client";
import { useUpload } from "./upload";
import type { Field, PageKind } from "../model/registry";
import { cx } from "../../../../blocks/props";
import ui from "../../../shared/ui/ui.module.css";
import s from "./fields.module.css";

// Поля панели свойств. Каждое получает текущее значение props[key] и сообщает новое;
// undefined — убрать поле из props. error — текст ошибки сервера для этого поля.

type FieldProps<F extends Field> = {
  field: F;
  value: unknown;
  onChange: (v: unknown) => void;
  error?: string;
  products: ProductListItem[];
  page: PageKind;
  /** Куда могут вести ссылки «к блоку»: [id, подпись] других блоков страницы (scrollTargets). */
  targets: [string, string][];
};

export function PropField(props: FieldProps<Field>) {
  const { field } = props;
  switch (field.kind) {
    case "text":
    case "textarea":
      return <TextField {...props} field={field} />;
    case "number":
      return <NumberField {...props} field={field} />;
    case "select":
      return <SelectField {...props} field={field} />;
    case "toggle":
      return <ToggleField {...props} field={field} />;
    case "source":
      return <SourceField {...props} field={field} />;
    case "links":
    case "link":
      return <LinksField {...props} field={field} />;
    case "cards":
      return <CardsField {...props} field={field} />;
    case "image":
      return <ImageField {...props} field={field} />;
  }
}

function ErrorText({ id, error }: { id: string; error?: string }) {
  return error ? (
    <p className={ui.errorSmall} id={id}>
      {error}
    </p>
  ) : null;
}

function TextField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "text" | "textarea" }>>) {
  const id = useId();
  const text = typeof value === "string" ? value : "";
  const Control = field.kind === "textarea" ? Textarea : Input;
  const pattern = field.kind === "text" ? field.pattern : undefined; // пусто — поле не заполнено
  const shown = (pattern && text !== "" && !pattern[0].test(text) ? pattern[1] : "") || error;
  return (
    <div className={s.prop}>
      <Label htmlFor={id}>{field.label}</Label>
      <Control
        id={id}
        value={text}
        maxLength={field.max}
        rows={field.kind === "textarea" ? 4 : undefined}
        placeholder={field.placeholder}
        aria-invalid={!!shown}
        aria-describedby={shown ? `${id}-err` : undefined}
        onChange={(e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => onChange(e.target.value)}
      />
      {!pattern && (
        <span className={cx(ui.mutedSmall, s.counter)}>
          {text.length} / {field.max}
        </span>
      )}
      <ErrorText id={`${id}-err`} error={shown} />
    </div>
  );
}

function NumberField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "number" }>>) {
  const id = useId();
  const current = typeof value === "number" ? String(value) : "";
  const [text, setText] = useState(current);
  useEffect(() => setText(current), [current]); // значение сменили снаружи (другой блок, отмена правок)
  const n = Number(text);
  const local = text !== "" && (!Number.isInteger(n) || n < field.min || n > field.max) ? `Целое число от ${field.min} до ${field.max}` : "";
  return (
    <div className={s.prop}>
      <Label htmlFor={id}>{field.label}</Label>
      <Input
        id={id}
        type="number"
        inputMode="numeric"
        min={field.min}
        max={field.max}
        value={text}
        aria-invalid={!!(local || error)}
        aria-describedby={local || error ? `${id}-err` : undefined}
        onChange={(e) => {
          setText(e.target.value);
          const v = Number(e.target.value);
          if (e.target.value !== "" && Number.isInteger(v) && v >= field.min && v <= field.max) onChange(v);
        }}
        onBlur={() => setText(current)} // неверное значение не сохраняется — вернуть последнее верное
      />
      <ErrorText id={`${id}-err`} error={local || error} />
    </div>
  );
}

function SelectField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "select" }>>) {
  const id = useId();
  return (
    <div className={s.prop}>
      <Label htmlFor={id}>{field.label}</Label>
      {/* «=» — пустая строка для Select кита значит «не выбрано», а у нас это вариант; не задано — первый вариант */}
      <Select
        value={`=${value ?? field.options[0][0]}`}
        onValueChange={(next) => {
          const v = next.slice(1);
          if (v === "" && field.optional) onChange(undefined);
          else onChange(field.numeric ? Number(v) : v);
        }}
      >
        <SelectTrigger id={id} aria-invalid={!!error}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {field.options.map(([v, label]) => (
            <SelectItem key={v} value={`=${v}`}>
              {label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <ErrorText id={`${id}-err`} error={error} />
    </div>
  );
}

function ToggleField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "toggle" }>>) {
  const id = useId();
  return (
    <div className={s.prop}>
      <Label className={s.toggle}>
        <Checkbox checked={value === undefined ? !!field.on : value === true} onCheckedChange={onChange} />
        {field.label}
      </Label>
      {field.hint && <p className={ui.mutedSmall}>{field.hint}</p>}
      <ErrorText id={`${id}-err`} error={error} />
    </div>
  );
}

type Source = { kind: "all_visible" | "same_subject" } | { kind: "manual"; nmIds: number[] };

function SourceField({ field, value, onChange, error, products, page }: FieldProps<Extract<Field, { kind: "source" }>>) {
  const name = useId();
  const kinds: [Source["kind"], string][] = [
    ["all_visible", "Все товары, показанные на витрине"],
    ...(page === "product" ? [["same_subject", "Похожие (тот же предмет на WB)"] as [Source["kind"], string]] : []), // на главной сервер этот вариант отклоняет
    ["manual", "Выбрать вручную"],
  ];
  const [q, setQ] = useState("");
  const src: Source = (value as Source) ?? { kind: "all_visible" };
  const picked = src.kind === "manual" ? src.nmIds : [];
  const isPicked = new Set(picked);
  const query = q.trim().toLowerCase();
  const list = products.filter(
    (p) => !query || p.title.toLowerCase().includes(query) || String(p.nmId) === query || (p.vendorCode ?? "").toLowerCase().includes(query),
  );
  const toggle = (nm: number) =>
    onChange({ kind: "manual", nmIds: isPicked.has(nm) ? picked.filter((x) => x !== nm) : [...picked, nm] });

  return (
    <fieldset className={s.prop}>
      <legend>{field.label}</legend>
      <RadioGroup value={src.kind} aria-label={field.label} onValueChange={(kind) => onChange(kind === "manual" ? { kind, nmIds: picked } : { kind })}>
        {kinds.map(([kind, label]) => (
          <Label key={kind} className={s.toggle}>
            <RadioGroupItem value={kind} />
            {label}
          </Label>
        ))}
      </RadioGroup>
      {src.kind === "manual" && (
        <div className={s.picker}>
          <Input type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Название, артикул или nmID" aria-label="Поиск товара" />
          <p className={ui.mutedSmall}>Выбрано: {picked.length}. Порядок — как выбирали.</p>
          <ul>
            {list.map((p) => (
              <li key={p.id}>
                <Label className={s.toggle}>
                  <Checkbox checked={isPicked.has(p.nmId)} onCheckedChange={() => toggle(p.nmId)} />
                  <span>
                    {p.title} <span className={ui.mutedSmall}>· {p.vendorCode || p.nmId}</span>
                  </span>
                </Label>
              </li>
            ))}
          </ul>
        </div>
      )}
      <ErrorText id={`${name}-err`} error={error} />
    </fieldset>
  );
}

type Action = { type: "open_url"; url: string; newTab?: boolean } | { type: "scroll_to"; blockId: string };
type Link = { label: string; action: Action };
type Card = { title: string; text: string };

const SITE = " "; // не id блока: в нём не бывает пробела
const newLink = (): Link => ({ label: "", action: { type: "open_url", url: "https://", newTab: true } });

/** Ссылки шапки и подвала (до 8) или одна кнопка баннера (field.kind "link": нет кнопки — undefined). */
function LinksField({ field, value, onChange, error, targets }: FieldProps<Extract<Field, { kind: "links" | "link" }>>) {
  const one = field.kind === "link";
  const items = one ? (value ? [value as Link] : []) : Array.isArray(value) ? (value as Link[]) : [];
  return (
    <ListEditor
      label={field.label}
      items={items}
      onChange={(list) => onChange(one ? list[0] : list)}
      make={newLink}
      noun={one ? ["кнопки", "кнопку"] : ["ссылки", "ссылку"]}
      add={one ? "Добавить кнопку" : "Добавить ссылку"}
      max={one ? 1 : 8}
      error={error}
      row={(link, set, name) => <LinkRow link={link} set={set} name={name} targets={targets} />}
    />
  );
}

/** Подпись и куда ведёт ссылка: на сайт по https или к другому блоку этой страницы. */
function LinkRow({ link, set, name, targets }: { link: Link; set: (l: Link) => void; name: string; targets: [string, string][] }) {
  const a = link.action;
  const target = a.type === "scroll_to" ? a.blockId : "";
  const lost = target !== "" && !targets.some(([id]) => id === target); // блок удалили со страницы
  return (
    <>
      <Input aria-label={`Подпись ${name}`} placeholder="Подпись" maxLength={40} value={link.label} onChange={(e) => set({ ...link, label: e.target.value })} />
      <Select value={target || SITE} onValueChange={(v) => set({ ...link, action: v === SITE ? newLink().action : { type: "scroll_to", blockId: v } })}>
        <SelectTrigger aria-label={`Цель ${name}`} aria-invalid={lost}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={SITE}>Ссылка на сайт</SelectItem>
          {targets.map(([id, label]) => (
            <SelectItem key={id} value={id}>
              {label}
            </SelectItem>
          ))}
          {lost && <SelectItem value={target}>Блок удалён — выберите другой</SelectItem>}
        </SelectContent>
      </Select>
      {a.type === "open_url" && (
        <Input
          aria-label={`Адрес ${name}`}
          placeholder="https://"
          value={a.url}
          aria-invalid={a.url !== "" && !a.url.startsWith("https://")}
          onChange={(e) => set({ ...link, action: { ...a, url: e.target.value } })}
        />
      )}
    </>
  );
}

/** Карточки «Преимуществ»: от 1 до 4, заголовок и текст. */
function CardsField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "cards" }>>) {
  return (
    <ListEditor
      label={field.label}
      items={Array.isArray(value) ? (value as Card[]) : []}
      onChange={onChange}
      make={() => ({ title: "", text: "" })}
      noun={["карточки", "карточку"]}
      add="Добавить карточку"
      min={1}
      max={4}
      error={error}
      row={(card, set, name) => (
        <>
          <Input aria-label={`Заголовок ${name}`} placeholder="Заголовок" maxLength={40} value={card.title} onChange={(e) => set({ ...card, title: e.target.value })} />
          <Textarea aria-label={`Текст ${name}`} placeholder="Текст" maxLength={160} rows={2} value={card.text} onChange={(e) => set({ ...card, text: e.target.value })} />
        </>
      )}
    />
  );
}

let rowSeq = 0;
const newRowKey = () => `row-${++rowSeq}`;

type ListProps<T> = {
  label: string;
  items: T[];
  onChange: (items: T[]) => void;
  make: () => T;
  noun: [gen: string, acc: string]; // «Подпись ссылки 1», «Убрать ссылку 1»
  add: string;
  min?: number;
  max: number;
  error?: string;
  /** Поля строки; name — «ссылки 2» для подписей полей. */
  row: (item: T, set: (next: T) => void, name: string) => ReactNode;
};

/** Список строк с добавлением и удалением: ссылки, кнопка баннера, карточки. */
function ListEditor<T>({ label, items, onChange, make, noun, add, min = 0, max, error, row }: ListProps<T>) {
  const id = useId();
  // Ключи строк живут только здесь: в данные блока они не попадают (сервер лишние поля отклоняет).
  // При удалении из середины строки не переиспользуют чужие поля ввода.
  const [keys, setKeys] = useState(() => items.map(newRowKey));
  const synced = keys.length === items.length;
  if (!synced) setKeys(items.map(newRowKey)); // список сменили снаружи (отмена правок)
  const num = (i: number) => (max > 1 ? ` ${i + 1}` : "");
  const remove = (i: number) => {
    setKeys(keys.filter((_, j) => j !== i));
    onChange(items.filter((_, j) => j !== i));
  };
  const append = () => {
    setKeys([...keys, newRowKey()]);
    onChange([...items, make()]);
  };
  return (
    <fieldset className={s.prop} aria-describedby={error ? `${id}-err` : undefined}>
      <legend>{label}</legend>
      {synced &&
        items.map((item, i) => (
          <div key={keys[i]} className={s.row}>
            <div className={s.rowFields}>{row(item, (next) => onChange(items.map((x, j) => (j === i ? next : x))), `${noun[0]}${num(i)}`)}</div>
            <Button type="button" variant="ghost" size="icon-sm" aria-label={`Убрать ${noun[1]}${num(i)}`} disabled={items.length <= min} onClick={() => remove(i)}>
              ✕
            </Button>
          </div>
        ))}
      {items.length < max && (
        <Button type="button" variant="outline" onClick={append}>
          {add}
        </Button>
      )}
      <ErrorText id={`${id}-err`} error={error} />
    </fieldset>
  );
}

/** Своя картинка: превью, «Загрузить» / «Заменить», «Убрать». Значение — имя файла <sha256>.<ext>. */
function ImageField({ field, value, onChange, error }: FieldProps<Extract<Field, { kind: "image" }>>) {
  const id = useId();
  const file = typeof value === "string" && value ? value : undefined;
  const { busy, error: uploadError, upload } = useUpload(field.media);
  const shown = uploadError ?? error;
  return (
    <div className={s.prop}>
      <Label asChild>
        <span id={`${id}-label`}>{field.label}</span>
      </Label>
      {file && <img className={s.image} src={adminApi.mediaUrl(file)} alt={`${field.label}: загружено`} />}
      <div className={s.imageActions}>
        <label className={cx(buttonVariants({ variant: "outline" }), s.upload, busy && s.busy)}>
          {busy ? "Загружаем…" : file ? "Заменить" : "Загрузить"}
          <input
            type="file"
            className={ui.srOnly}
            accept="image/png,image/jpeg,image/webp"
            disabled={busy}
            aria-labelledby={`${id}-label`}
            aria-describedby={`${id}-hint${shown ? ` ${id}-err` : ""}`}
            onChange={async (e) => {
              const f = e.target.files?.[0];
              e.target.value = ""; // тот же файл можно выбрать снова
              const name = f && (await upload(f));
              if (name) onChange(name);
            }}
          />
        </label>
        {file && (
          <Button type="button" variant="outline" onClick={() => onChange(undefined)}>
            Убрать
          </Button>
        )}
      </div>
      <p className={ui.mutedSmall} id={`${id}-hint`}>
        {field.hint}
      </p>
      <ErrorText id={`${id}-err`} error={shown} />
    </div>
  );
}
