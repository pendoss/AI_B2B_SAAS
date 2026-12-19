import s from "./footer.module.css";
import { Links } from "./links";
import base from "./page.module.css";
import { list, str } from "./props";
import type { BlockProps, Link } from "./types";

export type Contact = { kind: string; label: string; href: string };

export function Footer({ block: { props, data }, ctx }: BlockProps) {
  const contacts = list<Contact>(data, "contacts");
  return (
    <footer className={s.footer}>
      <Links links={list<Link>(props, "links")} ctx={ctx} label="Ссылки магазина" className={s.links} />
      {contacts.length > 0 && (
        <ul className={s.contacts} aria-label="Контакты">
          {contacts.map((c) => (
            <li key={c.kind}>
              <a href={c.href} {...(c.kind !== "phone" && { target: "_blank", rel: "noopener noreferrer" })}>
                {c.label}
              </a>
            </li>
          ))}
        </ul>
      )}
      {str(props, "text") && <p>{str(props, "text")}</p>}
      <p className={base.muted}>{str(data, "legal")} · покупка и доставка — на Wildberries</p>
    </footer>
  );
}
