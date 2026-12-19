import { Badge, Button, CodeBlock } from "@larek/ui";
import type { SiteVersion } from "../../shared/api/client";
import { formatJson } from "../builder/model/document";
import { Confirm } from "./Confirm/Confirm";
import { PageHeader } from "../../shared/ui/PageHeader/PageHeader";
import { SiteStatus } from "../../shared/site/SiteStatus";
import { useVersions, type VersionsState } from "./useVersions";
import { siteState } from "../../shared/site/siteState";
import ui from "../../shared/ui/ui.module.css";
import s from "./Versions.module.css";

// Версии витрины: каждая публикация — версия. Здесь видно, что сейчас на витрине,
// можно посмотреть манифест любой версии, откатиться на неё или снять витрину.

const date = new Intl.DateTimeFormat("ru-RU", {
  dateStyle: "long",
  timeStyle: "short",
});

type Actions = ReturnType<typeof useVersions>;

export function Versions({ active, onSignedOut }: { active: boolean; onSignedOut: () => void }) {
  const v = useVersions(onSignedOut, active);
  const { state } = v;

  if (state.status === "loading") return <p className={ui.muted}>Загружаем версии витрины…</p>;
  if (state.status === "failed") {
    return (
      <div className={ui.stack}>
        <p className={ui.error}>Не удалось загрузить версии витрины.</p>
        <Button variant="outline" onClick={v.retry}>Попробовать ещё раз</Button>
      </div>
    );
  }

  const site = state.site && siteState(state.site, state.items);
  return (
    <section className={s.versions} aria-labelledby="versions-title">
      <PageHeader
        title="Версии витрины"
        id="versions-title"
        secondary={site?.kind === "live" && <Confirm label="Снять с публикации" question="Снять витрину с публикации?" disabled={state.busy} onConfirm={() => void v.unpublish()} />}
      >
        <SiteStatus state={site} />
      </PageHeader>
      <p className={state.notice?.error ? ui.errorSmall : ui.mutedSmall} role="status">
        {state.notice?.text}
      </p>
      {state.items.length === 0 ? (
        <p className={ui.muted}>Версий пока нет — опубликуйте витрину в конструкторе.</p>
      ) : (
        <ol className={s.list}>
          {state.items.map((item) => (
            <Version key={item.number} item={item} state={state} actions={v} />
          ))}
        </ol>
      )}
    </section>
  );
}

function Version({ item, state, actions }: { item: SiteVersion; state: VersionsState; actions: Actions }) {
  const n = item.number;
  const detail = state.detail?.number === n ? state.detail : undefined;
  return (
    <li className={s.version} aria-labelledby={`version-${n}`}>
      <div className={ui.toolbar}>
        <p>
          <strong id={`version-${n}`}>Версия {n}</strong>
          {item.current && <Badge variant="success">текущая</Badge>}
          <span className={ui.mutedSmall}>
            {date.format(new Date(item.createdAt))} · товаров: {item.productsCount}
          </span>
        </p>
        <Button type="button" variant="outline" size="sm" aria-expanded={!!detail} aria-describedby={`version-${n}`} onClick={() => void actions.view(n)}>
          Посмотреть JSON
        </Button>
        {!item.current && (
          <Confirm
            label="Откатить на эту версию"
            describedBy={`version-${n}`}
            question={`Откатить витрину на версию ${n}?`}
            disabled={state.busy}
            onConfirm={() => void actions.restore(n)}
          />
        )}
      </div>
      {detail && (
        <div className={ui.stack}>
          {detail.failed && <p className={ui.errorSmall}>Не удалось загрузить версию {n}.</p>}
          {!detail.failed && detail.manifest === undefined && <p className={ui.mutedSmall}>Загружаем версию {n}…</p>}
          {detail.manifest !== undefined && (
            <CodeBlock code={formatJson(detail.manifest)} filename={`version-${n}.json`} className={ui.code} tabIndex={0} role="region" aria-label={`Манифест версии ${n}`} />
          )}
          <Button type="button" variant="outline" size="sm" onClick={actions.close}>
            Закрыть
          </Button>
        </div>
      )}
    </li>
  );
}
