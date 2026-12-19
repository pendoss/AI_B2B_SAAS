import type { ReactNode } from "react";
import ui from "../ui.module.css";
import s from "./PageHeader.module.css";

type Props = {
  title: string;
  id?: string;
  /** Заголовок только для читалки экрана — когда раздел и так ясен по вкладке, а место нужно действиям */
  hideTitle?: boolean;
  /** Ссылка «назад» над заголовком */
  back?: ReactNode;
  /** Под заголовком или рядом: статус, переключатели */
  children?: ReactNode;
  /** Действия справа: второстепенные всегда левее главного */
  secondary?: ReactNode;
  primary?: ReactNode;
};

/** Шапка экрана: заголовок, необязательная ссылка назад, действия в одном порядке на всех экранах. */
export function PageHeader({ title, id, hideTitle, back, children, secondary, primary }: Props) {
  return (
    <div className={s.header}>
      {back && <div className={s.back}>{back}</div>}
      <h1 id={id} className={hideTitle ? ui.srOnly : undefined}>
        {title}
      </h1>
      {children}
      {(secondary || primary) && (
        <div className={s.actions}>
          {secondary}
          {primary}
        </div>
      )}
    </div>
  );
}
