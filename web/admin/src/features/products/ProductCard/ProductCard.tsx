import { Checkbox } from "@larek/ui";
import type { ProductListItem } from "../../../shared/api/client";
import { Photo } from "../Photo/Photo";
import { VisibilitySwitch } from "../VisibilitySwitch/VisibilitySwitch";
import { RouteLink } from "../../../shared/route/RouteLink";
import { cx } from "../../../../blocks/props";
import ui from "../../../shared/ui/ui.module.css";
import s from "./ProductCard.module.css";

type Props = {
  product: ProductListItem;
  selected: boolean;
  /** range — с Shift: отметить отрезок от прошлого отмеченного */
  onSelect: (range: boolean) => void;
  onOpen: (id: string) => void;
  onVisible: (visible: boolean) => void;
};

/** Карточка товара в списке кабинета — только разметка; клик открывает товар, флажок — выбирает. */
export function ProductCard({ product: p, selected, onSelect, onOpen, onVisible }: Props) {
  return (
    <li className={cx(s.card, selected && s.selected)}>
      <label className={s.pick}>
        <Checkbox aria-label={`Выбрать: ${p.title}`} checked={selected} onClick={(e) => onSelect(e.shiftKey)} />
      </label>
      <RouteLink to={{ name: "product", id: p.id }} onGo={() => onOpen(p.id)}>
        <Photo src={p.photo} alt="" loading="lazy" />
        <div className={s.title}>{p.title}</div>
        <div className={ui.mutedSmall}>
          {p.brand && `${p.brand} · `}арт. {p.vendorCode || "—"} · nmID {p.nmId}
        </div>
        <div className={ui.mutedSmall}>фото: {p.photosCount}</div>
      </RouteLink>
      <VisibilitySwitch product={p} onChange={onVisible} />
    </li>
  );
}
