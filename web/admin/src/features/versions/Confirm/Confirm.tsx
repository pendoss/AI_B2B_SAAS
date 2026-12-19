import { Button } from "@larek/ui";
import { useRef, useState } from "react";
import { flushSync } from "react-dom";
import ui from "../../../shared/ui/ui.module.css";

type Props = {
  label: string;
  question: string;
  disabled?: boolean;
  describedBy?: string;
  onConfirm: () => void;
};

/**
 * Кнопка необратимого действия с подтверждением на месте: нажатие — вопрос и «Да / Отмена».
 * Фокус переходит на «Отмена» (безопасный выбор), после отмены — обратно на кнопку; Escape — отмена.
 */
export function Confirm({ label, question, disabled, describedBy, onConfirm }: Props) {
  const [asking, setAsking] = useState(false);
  const button = useRef<HTMLButtonElement>(null);

  function cancel() {
    flushSync(() => setAsking(false));
    button.current?.focus();
  }

  if (!asking) {
    return (
      <Button ref={button} type="button" variant="outline" size="sm" className={ui.dangerText} disabled={disabled} aria-describedby={describedBy} onClick={() => setAsking(true)}>
        {label}
      </Button>
    );
  }
  return (
    <span className={ui.toolbar} role="group" aria-label={question} onKeyDown={(e) => e.key === "Escape" && cancel()}>
      <span>{question}</span>
      <Button
        type="button"
        variant="destructive"
        size="sm"
        onClick={() => {
          setAsking(false);
          onConfirm();
        }}
      >
        Да
      </Button>
      <Button type="button" variant="outline" size="sm" autoFocus onClick={cancel}>
        Отмена
      </Button>
    </span>
  );
}
