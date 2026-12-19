import { Button } from "@larek/ui";
import { useEffect, useState, type FormEvent } from "react";
import { adminApi, settle } from "../../../shared/api/admin";
import type { Me } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";
import { useSignIn } from "../model/signIn";
import { sessionStage } from "../model/session";
import { Modal } from "../../../shared/ui/Modal/Modal";
import { TokenField, tokenFilled } from "../TokenField/TokenField";
import ui from "../../../shared/ui/ui.module.css";
import s from "./SessionGuard.module.css";

const LEFT = { 60: "меньше часа", 30: "меньше 30 минут", 15: "меньше 15 минут" };

type Props = { me: Me; onRenewed: (me: Me) => void; onSignedOut: () => void };

/**
 * Конец сессии: за час, 30 и 15 минут — напоминание, в конце — окно входа. Вход идёт поверх
 * кабинета, поэтому открытая страница и несохранённые правки остаются на месте.
 */
export function SessionGuard({ me, onRenewed, onSignedOut }: Props) {
  const expiresAt = me.sessionExpiresAt;
  const [now, setNow] = useState(Date.now);
  const [closed, setClosed] = useState<string>(); // закрытое напоминание; следующее покажется
  const [open, setOpen] = useState(false);
  const renewed = useLatest(onRenewed);
  const stage = sessionStage(expiresAt, now);
  const notice = `${expiresAt} ${stage}`;

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 10_000);
    return () => clearInterval(t);
  }, []);

  // Сессию могли продлить в другой вкладке (cookie общая) — перед каждым напоминанием сверяемся с сервером.
  useEffect(() => {
    if (stage === undefined) return;
    let alive = true;
    void settle(adminApi.me()).then((res) => alive && res.ok && renewed.current(res.data));
    return () => {
      alive = false;
    };
  }, [stage, expiresAt, renewed]);

  if (open || stage === 0) {
    return (
      <Relogin
        me={me}
        ended={stage === 0}
        onClose={() => setOpen(false)}
        onSignedOut={onSignedOut}
        onSignedIn={(next) => {
          setOpen(false);
          setNow(Date.now());
          onRenewed(next);
        }}
      />
    );
  }
  if (stage === undefined || closed === notice) return null;
  const time = new Date(expiresAt).toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit" });
  return (
    <div className={s.notice} role="alert">
      <p>
        <strong>Сессия закончится в {time}</strong> — осталось {LEFT[stage]}. Войдите по токену ещё раз, чтобы продолжить работу.
      </p>
      <div className={ui.toolbar}>
        <Button size="sm" onClick={() => setOpen(true)}>
          Продлить сессию
        </Button>
        <Button size="sm" variant="ghost" onClick={() => setClosed(notice)}>
          Позже
        </Button>
      </div>
    </div>
  );
}

type ReloginProps = { me: Me; ended: boolean; onClose: () => void; onSignedIn: (me: Me) => void; onSignedOut: () => void };

function Relogin({ me, ended, onClose, onSignedIn, onSignedOut }: ReloginProps) {
  const [token, setToken] = useState("");
  const { busy, error, byToken } = useSignIn(onSignedIn);
  // Сессия не живёт дольше токена WB: если они заканчиваются вместе, прежний токен её не продлит.
  const tokenEnds = !!me.token.expiresAt && Date.parse(me.token.expiresAt) - Date.parse(me.sessionExpiresAt) < 60_000;

  function submit(e: FormEvent) {
    e.preventDefault();
    byToken(token);
  }

  async function signOut() {
    await adminApi.logout();
    onSignedOut();
  }

  return (
    <Modal title={ended ? "Сессия закончилась" : "Продлить сессию"} onClose={ended ? undefined : onClose} onInteractOutside={(e) => e.preventDefault()}>
      <form className={s.relogin} onSubmit={submit}>
        <p className={ui.muted}>
          Вставьте токен WB магазина «{me.shopName}». Вы останетесь на этой странице, несохранённые правки не пропадут.
        </p>
        {tokenEnds && (
          <p>
            <strong>Срок токена …{me.token.last4} заканчивается вместе с сессией.</strong> Создайте новый в кабинете продавца: Профиль → Интеграции по API.
          </p>
        )}
        <TokenField value={token} onChange={setToken} error={error} />
        <div className={ui.toolbar}>
          <Button type="submit" disabled={!!busy || !tokenFilled(token)}>
            {busy ? "Проверяем токен…" : "Продлить сессию"}
          </Button>
          <Button type="button" variant="ghost" onClick={ended ? () => void signOut() : onClose}>
            {ended ? "Выйти" : "Позже"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
