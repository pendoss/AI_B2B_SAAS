import { useState } from "react";
import { adminApi } from "../../../shared/api/admin";
import type { Me, Problem } from "../../../shared/api/client";
import { loginErrorMessage } from "../../../shared/api/errors";

type Kind = "token" | "demo";

/** Вход по токену или в демо: успех — onSignedIn, ошибка — текст для формы. Общий для входа и продления сессии. */
export function useSignIn(onSignedIn: (me: Me) => void) {
  const [busy, setBusy] = useState<Kind | false>(false);
  const [error, setError] = useState<string | null>(null);

  async function signIn(kind: Kind, call: () => ReturnType<typeof adminApi.login>, message: (status: number, problem?: Partial<Problem>) => string) {
    setBusy(kind);
    setError(null);
    try {
      const res = await call();
      if (res.ok) return onSignedIn(res.data);
      setError(message(res.status, res.problem));
    } catch {
      setError(message(0));
    } finally {
      setBusy(false);
    }
  }

  return {
    busy,
    error,
    byToken: (token: string) => void signIn("token", () => adminApi.login(token), loginErrorMessage),
    demo: () => void signIn("demo", adminApi.demo, () => "Демо сейчас недоступно. Попробуйте через минуту."),
  };
}
