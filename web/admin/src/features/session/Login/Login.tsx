import { Button, Checkbox, Label } from "@larek/ui";
import { useState, type FormEvent } from "react";
import type { Me } from "../../../shared/api/client";
import { TokenField, tokenFilled } from "../TokenField/TokenField";
import { useSignIn } from "../model/signIn";
import ui from "../../../shared/ui/ui.module.css";
import s from "./Login.module.css";

export function Login({ onSignedIn }: { onSignedIn: (me: Me) => void }) {
  const [token, setToken] = useState("");
  const [consent, setConsent] = useState(false);
  const { busy, error, byToken, demo } = useSignIn(onSignedIn);

  function submit(e: FormEvent) {
    e.preventDefault();
    byToken(token);
  }

  return (
    <form className={s.card} onSubmit={submit}>
      <h1>Подключите магазин Wildberries</h1>
      <p className={ui.muted}>
        Создайте токен в кабинете продавца: Профиль → Интеграции по API. Тип «Базовый», категории «Контент» и
        «Вопросы и отзывы», галочка «Только чтение».
      </p>
      <TokenField value={token} onChange={setToken} error={error} />
      <Label className={s.consent}>
        <Checkbox checked={consent} onCheckedChange={(v) => setConsent(v === true)} required />
        <span>Согласен на обработку данных магазина по политике конфиденциальности</span>
      </Label>
      <Button type="submit" disabled={!!busy || !consent || !tokenFilled(token)}>
        {busy === "token" ? "Проверяем токен…" : "Подключить магазин"}
      </Button>
      <div className={s.demo}>
        <p className={ui.mutedSmall}>Нет токена под рукой? Посмотрите заполненный кабинет и витрину демо-магазина — без регистрации.</p>
        <Button type="button" variant="outline" disabled={!!busy} onClick={demo}>
          {busy === "demo" ? "Открываем демо…" : "Посмотреть демо"}
        </Button>
      </div>
    </form>
  );
}
