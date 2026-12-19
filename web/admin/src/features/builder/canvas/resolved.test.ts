// @vitest-environment jsdom
import { calls, mockApi } from "../../../test/fetchMock";
import { renderHook, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Block } from "../../../shared/api/client";
import { useResolved } from "./resolved";

const page = "0192f3c4-0000-7000-8000-00000000c002";
const route = `POST /v1/site/pages/${page}/preview`;
const blocks = [{ id: "r", type: "reviews", v: 1, props: {} }] as Block[];
const doc = { schema: "wbsite.page/1", page: { title: "Куртка" }, blocks: [{ ...blocks[0], data: { items: [{ rating: 5 }] } }] };

describe("useResolved", () => {
  it("data блоков и товар примера от сервера; в запросе — блоки черновика и nmId", async () => {
    mockApi({ [route]: { status: 200, body: doc } });
    const { result } = renderHook(() => useResolved(page, blocks, 101, () => undefined));
    await waitFor(() => expect(result.current.title).toBe("Куртка"));
    expect(result.current.byBlock.r).toEqual({ items: [{ rating: 5 }] });
    expect(calls[0].body).toEqual({ blocks, nmId: 101 });
  });

  it("409 — на витрине нет товаров; 401 — выход; сбой — прежние данные остаются", async () => {
    mockApi({ [route]: { status: 409, body: { title: "Нет товаров на витрине", status: 409 } } });
    let r = renderHook(() => useResolved(page, blocks, undefined, () => undefined));
    await waitFor(() => expect(r.result.current.noProducts).toBe(true));
    r.unmount();

    const out = vi.fn();
    mockApi({ [route]: { status: 401 } });
    r = renderHook(() => useResolved(page, blocks, undefined, out));
    await waitFor(() => expect(out).toHaveBeenCalled());
    r.unmount();

    let fail = false;
    mockApi({ [route]: () => (fail ? { status: 0 } : { status: 200, body: doc }) });
    const h = renderHook(({ b }) => useResolved(page, b, undefined, () => undefined), { initialProps: { b: blocks } });
    await waitFor(() => expect(h.result.current.title).toBe("Куртка"));
    fail = true;
    h.rerender({ b: [...blocks] });
    await waitFor(() => expect(calls).toHaveLength(2));
    expect(h.result.current.title).toBe("Куртка");
  });

  it("без страницы — пусто и без запросов", () => {
    mockApi({});
    const { result } = renderHook(() => useResolved(undefined, undefined, undefined, () => undefined));
    expect(result.current).toEqual({ byBlock: {} });
    expect(calls).toHaveLength(0);
  });
});
