import { useCallback, useEffect, useRef, useState } from "react";
import { adminApi } from "../../../shared/api/admin";
import { request } from "../../../shared/hooks/optimistic";
import type { SyncRun } from "../../../shared/api/client";
import { useLatest } from "../../../shared/hooks/latest";

// Наблюдатель за статусом импорта (паттерн «Наблюдатель»): источник сам опрашивает
// сервер, пока импорт идёт, и оповещает подписчиков. Подписчики не знают про
// таймеры и не решают, когда опрашивать.

export type ImportStatusEvent = {
  run?: SyncRun;
  /** импорт только что закончился: был running или его не было, а теперь он закончен */
  finished: boolean;
};

type Listener = (e: ImportStatusEvent) => void;

export class ImportStatusWatcher {
  private listeners = new Set<Listener>();
  private timer?: ReturnType<typeof setTimeout>;
  private stopped = true;
  private last?: SyncRun;
  private polled = false;
  private expected?: string; // прогон, которого ждём после refresh
  private seq = 0; // ответ устаревшего опроса отбрасывается

  constructor(
    private readonly fetchRun: () => Promise<SyncRun | undefined>,
    private readonly intervalMs = 3000,
  ) {}

  subscribe(listener: Listener): () => void {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  start() {
    this.stopped = false;
    void this.tick();
  }

  stop() {
    this.stopped = true;
    clearTimeout(this.timer);
  }

  /** Поставлен импорт id: опрашивать, пока он не появится и не закончится. */
  refresh(id: string) {
    this.expected = id;
    this.last = undefined;
    this.polled = true;
    clearTimeout(this.timer);
    void this.tick();
  }

  private async tick() {
    const seq = ++this.seq;
    const run = await this.fetchRun().catch(() => this.last); // сеть моргнула — прежний статус, опрос продолжается
    if (this.stopped || seq !== this.seq) return;
    if (this.expected && run?.id !== this.expected) {
      this.timer = setTimeout(() => void this.tick(), this.intervalMs);
      return;
    }
    this.expected = undefined;
    // Быстрый импорт успевает закончиться между опросами: «не было» → «done» — тоже окончание.
    // На первом опросе «не было» ничего не значит: список и так загружен свежим.
    const finished =
      !!run && run.status !== "running" && (this.last?.status === "running" || (this.polled && !this.last));
    this.last = run;
    this.polled = true;
    this.listeners.forEach((l) => l({ run, finished }));
    // Опрашиваем, пока импорта нет или он идёт; после окончания — тишина.
    if (!run || run.status === "running") this.timer = setTimeout(() => void this.tick(), this.intervalMs);
  }
}

/**
 * Импорт карточек или отзывов: последний прогон и запуск нового. busy — идёт или ждёт лимита WB,
 * второй раз запускать не нужно. onFinished вызывается, когда импорт закончился.
 */
export function useImport(kind: SyncRun["kind"], onUnauthorized: () => void, onFinished?: () => void) {
  const [run, setRun] = useState<SyncRun | undefined>();
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState<string>();
  const on = useLatest({ finished: onFinished, unauthorized: onUnauthorized });
  const watcher = useRef<ImportStatusWatcher>();

  useEffect(() => {
    // Отзывы грузятся до часа — опрашиваем реже.
    const w = new ImportStatusWatcher(() => adminApi.lastRun(kind), kind === "reviews" ? 15_000 : undefined);
    watcher.current = w;
    const unsubscribe = w.subscribe(({ run, finished }) => {
      setRun(run);
      setStarting(false);
      if (finished) on.current.finished?.();
    });
    w.start();
    return () => {
      unsubscribe();
      w.stop();
    };
  }, [kind, on]);

  const refresh = useCallback(async () => {
    setError(undefined);
    setStarting(true);
    const job = await request(
      () => adminApi.sync(kind),
      { unauthorized: () => on.current.unauthorized(), error: setError },
      "Не удалось запустить обновление. Попробуйте ещё раз.",
    );
    if (job) watcher.current?.refresh(job.jobId);
    else setStarting(false);
  }, [kind, on]);

  return { run, busy: starting || run?.status === "running", error, refresh };
}
