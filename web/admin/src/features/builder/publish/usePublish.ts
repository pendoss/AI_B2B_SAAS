import { useCallback, useEffect, useRef, useState } from "react";
import { adminApi, settle } from "../../../shared/api/admin";
import type { FieldError, Job } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";
import { request, type RequestHandlers } from "../../../shared/hooks/optimistic";
import { siteChanged } from "../../../shared/site/useSiteStatus";

// Публикация витрины: запрос ставит задачу, хук опрашивает её до конца и после
// успеха узнаёт, сколько товаров в новой версии и где открыть витрину.

export type PublishState =
  | { phase: "idle" | "running" }
  | { phase: "done"; productsCount?: number; url?: string; saved?: { kind: string; at: string }[] }
  | { phase: "failed"; text: string; errors?: FieldError[] };

const FAILED = "Не удалось опубликовать. Проверьте связь и попробуйте ещё раз.";
const pending = (job: Job) => job.status === "queued" || job.status === "running";

/** Состояние публикации и запуск; 401 — onUnauthorized. intervalMs — пауза между опросами задачи. */
export function usePublish(onUnauthorized: () => void, intervalMs = 1000) {
  const [state, setState] = useState<PublishState>({ phase: "idle" });
  const unauthorized = useLatest(onUnauthorized);
  const alive = useRef(true); // экран закрыли — опрос прекращается

  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const publish = useCallback(async () => {
    setState({ phase: "running" });
    const on: RequestHandlers = {
      unauthorized: () => unauthorized.current(),
      error: (text, problem) => setState({ phase: "failed", text, errors: problem?.errors }),
    };
    const ref = await request(adminApi.publish, on, FAILED);
    if (!ref) return;
    let job: Job | undefined;
    do {
      await new Promise((r) => setTimeout(r, intervalMs));
      job = alive.current ? await request(() => adminApi.job(ref.jobId), on, FAILED) : undefined;
    } while (job && pending(job));
    if (!job || !alive.current) return;
    if (job.status === "failed") return setState({ phase: "failed", text: job.error || "Публикация не удалась. Попробуйте ещё раз." });
    siteChanged();
    const [versions, site] = await Promise.all([settle(adminApi.versions()), settle(adminApi.site())]);
    setState({
      phase: "done",
      productsCount: versions.ok ? versions.data.items.find((v) => v.current)?.productsCount : undefined,
      url: site.ok ? site.data.url : undefined,
      // Публикуется сохранённый черновик: когда сохранена каждая страница (правку из другой вкладки видно здесь).
      saved: site.ok ? site.data.pages.map((p) => ({ kind: p.kind, at: p.updatedAt })) : undefined,
    });
  }, [unauthorized, intervalMs]);

  return { state, publish };
}
