import { href, imageSrc, Links } from "./links";
import s from "./header.module.css";
import { bool, list, str } from "./props";
import type { BlockProps, Image, Link } from "./types";

export function Header({ block: { props, data }, ctx }: BlockProps) {
  const title = str(data, "shopTitle");
  return (
    <header className={s.header}>
      <a href={href(ctx, "/")} className={s.home}>
        {bool(props, "showLogo", true) &&
          (data.logo ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img className={s.logoImage} src={imageSrc(ctx, data.logo as Image)} alt="" width={40} height={40} />
          ) : (
            <span className={s.logo} aria-hidden="true">
              {title.slice(0, 1)}
            </span>
          ))}
        {title}
      </a>
      <Links links={list<Link>(props, "links")} ctx={ctx} label="Разделы магазина" className={s.links} />
    </header>
  );
}
