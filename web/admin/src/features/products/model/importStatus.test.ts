// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { SyncRun } from "../../../shared/api/client";
import { ImportStatusWatcher, type ImportStatusEvent } from "./importStatus";

const run = (status: SyncRun["status"]) => ({ status }) as SyncRun;

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("ImportStatusWatcher", () => {
  it("опрашивает, пока импорт идёт, оповещает всех подписчиков и сообщает об окончании", async () => {
    const answers = [run("running"), run("running"), run("done")];
    const fetchRun = vi.fn(async () => answers.shift());
    const w = new ImportStatusWatcher(fetchRun, 1000);
    const a: ImportStatusEvent[] = [];
    const b: ImportStatusEvent[] = [];
    w.subscribe((e) => a.push(e));
    w.subscribe((e) => b.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(5000);
    expect(fetchRun).toHaveBeenCalledTimes(3); // после done опрос прекращается
    expect(a.map((e) => [e.run?.status, e.finished])).toEqual([
      ["running", false],
      ["running", false],
      ["done", true],
    ]);
    expect(b).toEqual(a);
  });

  it("отписка и stop прекращают оповещения", async () => {
    const fetchRun = vi.fn(async () => run("running"));
    const w = new ImportStatusWatcher(fetchRun, 1000);
    const seen: ImportStatusEvent[] = [];
    const unsubscribe = w.subscribe((e) => seen.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(0);
    unsubscribe();
    await vi.advanceTimersByTimeAsync(1000);
    expect(seen).toHaveLength(1);
    w.stop();
    await vi.advanceTimersByTimeAsync(5000);
    expect(fetchRun).toHaveBeenCalledTimes(2);
  });

  it("импорт закончился между опросами (не было → done) — тоже окончание", async () => {
    const answers: (SyncRun | undefined)[] = [undefined, run("done")];
    const w = new ImportStatusWatcher(async () => answers.shift(), 1000);
    const events: ImportStatusEvent[] = [];
    w.subscribe((e) => events.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(3000);
    expect(events.map((e) => [e.run?.status, e.finished])).toEqual([
      [undefined, false],
      ["done", true],
    ]);
  });

  it("первый опрос уже видит законченный импорт — не окончание (список и так свежий)", async () => {
    const w = new ImportStatusWatcher(async () => run("done"), 1000);
    const events: ImportStatusEvent[] = [];
    w.subscribe((e) => events.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(3000);
    expect(events.map((e) => e.finished)).toEqual([false]);
  });

  it("импорта ещё нет — продолжает ждать его появления", async () => {
    const answers: (SyncRun | undefined)[] = [undefined, run("running"), run("failed")];
    const w = new ImportStatusWatcher(async () => answers.shift(), 1000);
    const events: ImportStatusEvent[] = [];
    w.subscribe((e) => events.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(3000);
    expect(events.map((e) => e.finished)).toEqual([false, false, true]);
  });

  it("refresh: ждёт новый прогон, прежний не принимает за него; сбой сети опрос не прерывает", async () => {
    const done = (id: string) => ({ id, status: "done" }) as SyncRun;
    const answers = [async () => done("old"), async () => done("old"), async () => Promise.reject(new Error("net")), async () => done("new")];
    const w = new ImportStatusWatcher(() => answers.shift()!(), 1000);
    const events: ImportStatusEvent[] = [];
    w.subscribe((e) => events.push(e));
    w.start();
    await vi.advanceTimersByTimeAsync(0);
    w.refresh("new");
    await vi.advanceTimersByTimeAsync(5000);
    expect(events.map((e) => [e.run?.id, e.finished])).toEqual([
      ["old", false],
      ["new", true],
    ]);
    expect(answers).toHaveLength(0);
  });
});
