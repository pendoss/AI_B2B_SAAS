import type { AnchorHTMLAttributes } from "react";
import { isPlainClick, navigate, routePath, type Route } from "./route";

type Props = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, "href" | "onClick"> & { to: Route; onGo?: () => void };

/** Ссылка внутри кабинета: обычный клик — переход без перезагрузки (или onGo), с Ctrl/Cmd/Shift — как у браузера. */
export function RouteLink({ to, onGo, ...rest }: Props) {
  return (
    <a
      {...rest}
      href={routePath(to)}
      onClick={(e) => {
        if (!isPlainClick(e)) return;
        e.preventDefault();
        if (onGo) onGo();
        else navigate(to);
      }}
    />
  );
}
