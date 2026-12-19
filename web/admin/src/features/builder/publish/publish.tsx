import type { FieldError } from "../../../shared/api/client";
import type { PublishState } from "./usePublish";
import { keyed } from "../../../shared/keys";
import { pageTitles } from "../model/registry";
import ui from "../../../shared/ui/ui.module.css";
import s from "./publish.module.css";

// Строка публикации под панелью конструктора: что происходит, итог и ошибки правил публикации.
// Публикуется сохранённый черновик, поэтому при несохранённых правках — подсказка вместо итога.

export function publishText(s: PublishState, dirty: boolean): string {
  if (s.phase === "running") return "Публикуем…";
  if (dirty) return "Сначала сохраните изменения — публикуется сохранённый черновик";
  if (s.phase === "failed") return s.text;
  if (s.phase === "done") return s.productsCount === undefined ? "Опубликовано" : `Опубликовано товаров: ${s.productsCount}`;
  return "";
}

const time = new Intl.DateTimeFormat("ru-RU", { dateStyle: "short", timeStyle: "short" });

/** Когда сохранены опубликованные страницы: «Главная — 18.12.2026, 14:21; …». */
export function savedText(saved: { kind: string; at: string }[]): string {
  return saved.map((p) => `${pageTitles[p.kind as keyof typeof pageTitles] ?? p.kind} — ${time.format(new Date(p.at))}`).join("; ");
}

/** Ошибка правила публикации с названием страницы, если сервер её указал. */
export function publishErrorText(e: FieldError): string {
  return e.page ? `${pageTitles[e.page]}: ${e.message}` : e.message;
}

export function PublishStatus({ state, dirty }: { state: PublishState; dirty: boolean }) {
  const shown = state.phase !== "running" && !dirty;
  return (
    <div className={s.status} id="publish-status">
      <p className={shown && state.phase === "failed" ? ui.errorSmall : ui.mutedSmall} role="status">
        {publishText(state, dirty)}
        {shown && state.phase === "done" && state.url && (
          <>
            {" "}
            <a href={state.url} target="_blank" rel="noreferrer">
              Открыть витрину ↗
            </a>
          </>
        )}
      </p>
      {shown && state.phase === "done" && !!state.saved?.length && <p className={ui.mutedSmall}>Опубликованы страницы, сохранённые: {savedText(state.saved)}</p>}
      {state.phase === "failed" && !!state.errors?.length && (
        <ul className={ui.errorSmall}>
          {keyed(state.errors.map(publishErrorText), (t) => t).map(([key, text]) => (
            <li key={key}>{text}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
