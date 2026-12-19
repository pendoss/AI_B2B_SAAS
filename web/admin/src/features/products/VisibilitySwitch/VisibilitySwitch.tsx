import { Switch } from "@larek/ui";
import { archived } from "../model/visibility";
import s from "./VisibilitySwitch.module.css";

type Props = { product: { title: string; status: string; visible: boolean }; onChange: (visible: boolean) => void };

/** Переключатель «На витрине» — один для списка и карточки товара. В имени — название товара. */
export function VisibilitySwitch({ product: p, onChange }: Props) {
  const off = archived(p);
  const text = off ? "Снят с продажи" : "На витрине";
  return (
    <label className={s.switch}>
      <Switch
        aria-label={`${text}: ${p.title}`}
        checked={p.visible && !off}
        disabled={off}
        onCheckedChange={onChange}
      />
      {text}
    </label>
  );
}
