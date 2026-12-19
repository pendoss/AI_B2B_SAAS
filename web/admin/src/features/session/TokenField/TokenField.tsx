import { Label, Textarea } from "@larek/ui";
import { useId } from "react";
import ui from "../../../shared/ui/ui.module.css";
import s from "./TokenField.module.css";

const MIN_LENGTH = 20;

/** Похоже ли введённое на токен: до этого кнопка входа выключена. */
export const tokenFilled = (token: string) => token.trim().length >= MIN_LENGTH;

/** Поле токена WB и ошибка входа под ним. */
export function TokenField({ value, onChange, error }: { value: string; onChange: (token: string) => void; error: string | null }) {
  const id = useId();
  return (
    <div className={s.field}>
      <Label htmlFor={id}>Токен WB API</Label>
      <Textarea
        id={id}
        className={s.token}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        rows={4}
        spellCheck={false}
        autoComplete="off"
        required
        minLength={MIN_LENGTH}
        placeholder="eyJhbGciOi…"
      />
      {error && (
        <p className={ui.error} role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
