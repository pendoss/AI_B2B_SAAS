import type { ReactNode } from "react";
import { useRoute, type Route } from "../route/route";
import type { SiteState } from "./siteState";
import { RouteLink } from "../route/RouteLink";
import { cx } from "../../../blocks/props";
import ui from "../ui/ui.module.css";
import s from "./SiteStatus.module.css";

const builder: Route = { name: "builder", page: "catalog" };

const offline: Record<"draft" | "unpublished", [string, Route]> = {
  draft: ["Витрина ещё не опубликована", builder],
  unpublished: ["Витрина снята с публикации", { name: "versions" }],
};

/** Что сейчас с витриной и куда пойти: открыть её, опубликовать правки в конструкторе, вернуть в «Версиях». */
export function SiteStatus({ state }: { state?: SiteState }) {
  if (!state) return null;
  if (state.kind !== "live") {
    const [text, to] = offline[state.kind];
    return (
      <span className={s.status}>
        <Go to={to}>{text}</Go>
      </span>
    );
  }
  return (
    <span className={cx(s.status, state.stale ? s.warn : s.ok)}>
      {state.url ? (
        <a className={ui.link} href={state.url} target="_blank" rel="noreferrer">
          Витрина работает ↗
        </a>
      ) : (
        "Витрина работает"
      )}
      {state.version !== undefined && <span className={ui.mutedSmall}>версия {state.version}</span>}
      {state.stale && <Go to={builder}>Есть неопубликованные изменения</Go>}
    </span>
  );
}

/** Ссылка на раздел; если продавец уже в нём — просто текст. */
function Go({ to, children }: { to: Route; children: ReactNode }) {
  const [route] = useRoute();
  return route.name === to.name ? <span>{children}</span> : <RouteLink className={ui.link} to={to}>{children}</RouteLink>;
}
