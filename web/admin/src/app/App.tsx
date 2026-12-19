import { useEffect, useReducer } from "react";
import { adminApi } from "../shared/api/admin";
import type { Me } from "../shared/api/client";
import { SessionGuard } from "../features/session/SessionGuard/SessionGuard";
import { Login } from "../features/session/Login/Login";
import { useRoute } from "../shared/route/route";
import { Cabinet } from "./Cabinet/Cabinet";
import { initialSession, sessionReducer } from "../features/session/model/session";
import { cx } from "../../blocks/props";
import ui from "../shared/ui/ui.module.css";
import s from "./App.module.css";

export function App() {
  const [state, dispatch] = useReducer(sessionReducer, initialSession);
  const [route] = useRoute();
  const wide = state.kind === "signed-in" && route.name === "builder"; // конструктору нужна вся ширина
  const signedIn = (me: Me) => dispatch({ type: "signed-in", me });
  const signedOut = () => dispatch({ type: "signed-out" });

  useEffect(() => {
    adminApi
      .me()
      .then((result) => dispatch({ type: "checked", result }))
      .catch(() => dispatch({ type: "check-failed" }));
  }, []);

  return (
    <main className={cx(s.app, wide && s.wide)}>
      {state.kind === "loading" && <p className={ui.muted}>Загружаем…</p>}
      {state.kind === "error" && <p className={ui.error}>Не удалось связаться с сервисом. Обновите страницу через минуту.</p>}
      {state.kind === "anonymous" && <Login onSignedIn={signedIn} />}
      {state.kind === "signed-in" && (
        <>
          {/* key: вошли токеном другого магазина — кабинет открывается заново */}
          <Cabinet key={state.me.workspaceId} me={state.me} onSignedOut={signedOut} />
          {!state.me.demo && <SessionGuard me={state.me} onRenewed={signedIn} onSignedOut={signedOut} />}
        </>
      )}
    </main>
  );
}
