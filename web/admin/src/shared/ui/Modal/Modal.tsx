import { Dialog, DialogContent, DialogTitle } from "@larek/ui";
import { useEffect, useState, type ComponentProps } from "react";
import { cx } from "../../../../blocks/props";
import ui from "../ui.module.css";
import s from "./Modal.module.css";

type Props = Omit<ComponentProps<typeof DialogContent>, "title"> & {
  title: string;
  /** Заголовок только для читалки экрана */
  hideTitle?: boolean;
  /** Нет — окно нельзя закрыть, пока не сделано то, о чём оно просит */
  onClose?: () => void;
};

/**
 * Модальное окно кита: открыто сразу, Esc, крестик и нажатие мимо — onClose. После закрытия фокус
 * сразу возвращается, где был: следом может идти команда, которая переведёт его сама.
 */
export function Modal({ title, hideTitle, onClose, className, children, ...rest }: Props) {
  const [back] = useState(() => document.activeElement as HTMLElement | null); // до автофокуса поля в окне
  useEffect(() => () => back?.focus(), [back]);

  return (
    <Dialog open onOpenChange={(open) => !open && onClose?.()}>
      <DialogContent aria-describedby={undefined} className={cx(s.dialog, !onClose && s.locked, className)} onCloseAutoFocus={(e) => e.preventDefault()} {...rest}>
        <DialogTitle className={hideTitle ? ui.srOnly : undefined}>{title}</DialogTitle>
        {children}
      </DialogContent>
    </Dialog>
  );
}
