import { Button, Segmented, SegmentedItem } from "@larek/ui";
import type { Device } from "./canvas/preview";
import { isDirty } from "./model/model";
import { pageTitles, type PageKind } from "./model/registry";
import type { BuilderState } from "./model/builder";
import { MOD } from "../../shared/hooks/hotkeys";
import { PageHeader } from "../../shared/ui/PageHeader/PageHeader";
import { RouteLink } from "../../shared/route/RouteLink";
import ui from "../../shared/ui/ui.module.css";
import s from "./Builder.module.css";

export type View = "canvas" | "json";

const devices = [
  ["desktop", "Компьютер"],
  ["mobile", "Телефон"],
] as const;

type BarProps = {
  state: BuilderState;
  page: PageKind;
  device: Device;
  view: View;
  onDevice: (d: Device) => void;
  onJson: () => void;
  onDiscard: () => void;
  onSave: () => void;
  canPublish: boolean;
  onPublish: () => void;
};

/** Верхняя панель: выбор страницы, вид холста или JSON, статус, сохранение и публикация. */
export function BuilderBar({ state, page, device, view, onDevice, onJson, onDiscard, onSave, canPublish, onPublish }: BarProps) {
  const ps = state.pages[page]!;
  const dirty = isDirty(ps.saved, ps.draft);
  const saving = state.saving === page;
  const notice = state.notice?.page === page ? state.notice : undefined;
  return (
    <PageHeader
      title="Конструктор"
      hideTitle
      secondary={
        <>
          <span className={notice?.kind === "error" ? ui.errorSmall : ui.mutedSmall} role="status">
            {statusText(saving, notice?.text, dirty)}
          </span>
          <Button type="button" variant="outline" size="sm" disabled={!dirty || saving} onClick={onDiscard}>
            Отменить изменения
          </Button>
          <Button type="button" variant="outline" size="sm" disabled={!dirty || saving} onClick={onSave} title={`Сохранить (${MOD}S)`} aria-keyshortcuts="Control+S Meta+S">
            Сохранить
          </Button>
        </>
      }
      primary={
        <Button type="button" size="sm" disabled={!canPublish} aria-describedby="publish-status" onClick={onPublish}>
          Опубликовать
        </Button>
      }
    >
      <nav className={ui.toolbar} aria-label="Страница витрины">
        {(["catalog", "product"] as PageKind[]).map((k) => {
          const p = state.pages[k];
          return (
            <Button key={k} asChild size="sm" variant={k === page ? "secondary" : "ghost"}>
              <RouteLink to={{ name: "builder", page: k }} aria-current={k === page ? "page" : undefined}>
                {pageTitles[k]}
                {p && isDirty(p.saved, p.draft) && <span className={s.dot} title="Есть несохранённые изменения" aria-label=", не сохранено" />}
              </RouteLink>
            </Button>
          );
        })}
      </nav>
      {/* Пустое значение — нажали уже выбранный вид: остаётся он */}
      <Segmented aria-label="Вид холста" value={view === "json" ? "json" : device} onValueChange={(v) => (v === "json" ? onJson() : v && onDevice(v as Device))}>
        {devices.map(([d, label]) => (
          <SegmentedItem key={d} value={d}>
            {label}
          </SegmentedItem>
        ))}
        <SegmentedItem value="json" title="Документ страницы, который уйдёт на сервер">
          JSON
        </SegmentedItem>
      </Segmented>
    </PageHeader>
  );
}

function statusText(saving: boolean, notice: string | undefined, dirty: boolean) {
  if (saving) return "Сохраняем…";
  if (notice) return notice;
  return dirty ? "Есть несохранённые изменения" : "Все изменения сохранены";
}
