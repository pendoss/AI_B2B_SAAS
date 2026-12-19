import { Button } from "@larek/ui";
import { useEffect, useState, type ReactNode } from "react";
import { adminApi } from "../../shared/api/admin";
import { CommandMenu } from "../CommandMenu/CommandMenu";
import { HotkeysHelp } from "../HotkeysHelp/HotkeysHelp";
import { RouteLink } from "../../shared/route/RouteLink";
import { SiteStatus } from "../../shared/site/SiteStatus";
import { CABINET, useCommands } from "../../shared/hooks/commands";
import { MOD, useHotkeys } from "../../shared/hooks/hotkeys";
import { useSiteStatus } from "../../shared/site/useSiteStatus";
import type { Me } from "../../shared/api/client";
import { useRoute, type Route } from "../../shared/route/route";
import { Builder } from "../../features/builder/Builder";
import { Products } from "../../features/products/Products/Products";
import { Versions } from "../../features/versions/Versions";
import ui from "../../shared/ui/ui.module.css";
import s from "./Cabinet.module.css";

type Section = "products" | "builder" | "versions";

const tabs: { section: Section; label: string; route: Route }[] = [
  { section: "products", label: "Товары", route: { name: "products" } },
  { section: "builder", label: "Конструктор", route: { name: "builder", page: "catalog" } },
  { section: "versions", label: "Версии", route: { name: "versions" } },
];

/**
 * Кабинет продавца: шапка с вкладками, статусом витрины и меню команд (⌘K) и разделы.
 * Раздел, в который уже заходили, остаётся смонтированным и скрывается — при возврате на вкладку
 * поиск, прокрутка и несохранённые правки в конструкторе на месте.
 */
export function Cabinet({ me, onSignedOut }: { me: Me; onSignedOut: () => void }) {
  const [route, go] = useRoute();
  const section: Section = route.name === "builder" || route.name === "versions" ? route.name : "products";
  const [opened, setOpened] = useState<Partial<Record<Section, boolean>>>({ [section]: true });
  const [modal, setModal] = useState<"help" | "commands">();
  const site = useSiteStatus(onSignedOut);
  const url = site?.kind === "live" ? site.url : undefined;
  useHotkeys([
    { code: "Slash", shift: true, char: "?", keys: "?", label: "Горячие клавиши", group: CABINET, run: () => setModal("help") },
    { code: "KeyK", mod: true, inField: true, keys: `${MOD}K`, label: "Меню команд", group: CABINET, run: () => setModal("commands") },
  ]);
  useCommands(() => [
    ...tabs.filter((t) => t.section !== section).map((t) => ({ label: `Перейти: ${t.label}`, group: CABINET, run: () => go(t.route) })),
    ...(url ? [{ label: "Открыть витрину ↗", group: CABINET, run: () => window.open(url, "_blank", "noreferrer") }] : []),
    { label: "Горячие клавиши", group: CABINET, keys: "?", run: () => setModal("help") },
  ]);

  useEffect(() => {
    setOpened((o) => (o[section] ? o : { ...o, [section]: true }));
  }, [section]);

  const content: Record<Section, ReactNode> = {
    products: <Products onSignedOut={onSignedOut} />,
    builder: <Builder me={me} onSignedOut={onSignedOut} />,
    versions: <Versions active={section === "versions"} onSignedOut={onSignedOut} />,
  };

  async function signOut() {
    await adminApi.logout();
    onSignedOut();
  }

  return (
    <div className={s.cabinet}>
      <header className={s.topbar}>
        <div>
          <strong>{me.shopName}</strong>
          <span className={ui.muted}>
            {" "}
            {me.demo ? "· демо" : `· токен …${me.token.last4}`}
            {!me.demo && me.token.status === "expiring" && " · скоро истекает, замените токен"}
          </span>
        </div>
        <nav className={s.tabs} aria-label="Разделы кабинета">
          {tabs.map((t) => (
            <Button key={t.section} asChild size="sm" variant={section === t.section ? "secondary" : "ghost"}>
              <RouteLink to={t.route} aria-current={section === t.section ? "page" : undefined} onGo={() => section !== t.section && go(t.route)}>
                {t.label}
              </RouteLink>
            </Button>
          ))}
        </nav>
        <p role="status">
          <SiteStatus state={site} />
        </p>
        {/* «Горячие клавиши» — в меню команд и по «?» */}
        <Button variant="ghost" size="sm" onClick={() => setModal("commands")} aria-keyshortcuts="Control+K Meta+K">
          Команды <kbd>{MOD}K</kbd>
        </Button>
        <Button variant="ghost" size="sm" onClick={signOut}>
          Выйти
        </Button>
      </header>
      {me.demo && (
        <p className={s.demo} role="note">
          <span>
            <strong>Демо-магазин.</strong> Смотрите и пробуйте: конструктор и превью работают, но изменения не сохраняются и витрина не
            меняется.
          </span>
          <Button variant="outline" size="sm" onClick={signOut}>
            Подключить свой магазин
          </Button>
        </p>
      )}
      {modal === "help" && <HotkeysHelp onClose={() => setModal(undefined)} />}
      {modal === "commands" && <CommandMenu onClose={() => setModal(undefined)} />}

      {tabs.map(
        (t) =>
          opened[t.section] && (
            <div key={t.section} hidden={section !== t.section}>
              {content[t.section]}
            </div>
          ),
      )}
    </div>
  );
}
