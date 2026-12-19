import { Button, toast, Toaster } from "@larek/ui";
import { useState } from "react";
import type { Block, BlockType, Me } from "../../shared/api/client";
import { addBlock, canAdd, canRemove, describeChange, insertionPoint, isDirty, moveBlock, moveTarget, removeBlock, setProp } from "./model/model";
import { createDragSource } from "./canvas/drag";
import { PageJson } from "./json/json";
import type { Device, PreviewData } from "./canvas/preview";
import { PublishStatus } from "./publish/publish";
import { pageTitles, type PageKind } from "./model/registry";
import { useBuilder } from "./model/builder";
import { useResolved } from "./canvas/resolved";
import { usePublish } from "./publish/usePublish";
import { useLatest } from "../../shared/hooks/latest";
import { useUnsavedWarning } from "./model/unsaved";
import { useRoute } from "../../shared/route/route";
import { useCommands } from "../../shared/hooks/commands";
import { useHotkeys } from "../../shared/hooks/hotkeys";
import { BuilderBar, type View } from "./Bar";
import { Canvas } from "./canvas/Canvas";
import { builderCommands, builderHotkeys, focusBlock } from "./hotkeys";
import { Palette } from "./palette/Palette";
import { PropsPanel } from "./fields/Props";
import ui from "../../shared/ui/ui.module.css";
import s from "./Builder.module.css";

// Конструктор страниц витрины: слева блоки, в центре холст, справа свойства блока.
// Холст показывает превью на данных магазина; сохранение — черновик страницы,
// опубликованная витрина от него не меняется. Вид «JSON» вместо холста показывает
// документ страницы, который уйдёт на сервер. «Опубликовать» выкладывает сохранённые черновики
// обеих страниц на витрину. Части экрана — в папках рядом, правки страницы — в model/.

export function Builder({ me, onSignedOut }: { me: Me; onSignedOut: () => void }) {
  const { state, dispatch, preview, pickSample, save, setAccent, reload } = useBuilder(onSignedOut);
  const page = useLastBuilderPage();
  const [device, setDevice] = useState<Device>("desktop");
  const [view, setView] = useState<View>("canvas");
  const [drag] = useState(createDragSource);
  const publication = usePublish(onSignedOut);
  const [announcement, setAnnouncement] = useState(""); // состав и порядок блоков — читалке экрана
  const [route] = useRoute();
  const dirty = Object.values(state.pages).some((p) => p && isDirty(p.saved, p.draft));
  const canSave = dirty && !state.saving;
  const canPublish = !dirty && publication.state.phase !== "running";
  const keys = builderHotkeys(() => {
    const ps = state.pages[page];
    const sel = ps?.draft.find((b) => b.id === state.selected[page]);
    return {
      save: () => canSave && void save(page),
      undo,
      deselect: () => dispatch({ type: "select", page, id: undefined }),
      move: (d: number) => {
        const at = sel && moveTarget(ps!.draft, sel.id, d);
        if (at !== undefined) move(sel!.id, at);
      },
      remove: () => sel && canRemove(sel, page) && remove(sel.id),
    };
  });
  const latestUndo = useLatest(undo); // уведомление живёт дольше рендера, в котором удалили блок
  const active = route.name === "builder" && state.status === "ready";
  useHotkeys(keys, active);
  useCommands(() => builderCommands({ canSave, canPublish, save: () => void save(page), publish: () => void publication.publish() }), active);
  useUnsavedWarning(dirty);
  const resolved = useResolved(state.pages[page]?.id, state.pages[page]?.draft, preview.sample?.nmId, onSignedOut);

  if (state.status !== "ready") return <Loading failed={state.status === "failed"} onRetry={() => void reload()} />;

  const ps = state.pages[page];
  if (!ps) return <p className={ui.error}>У витрины нет страницы «{pageTitles[page]}».</p>;

  const selected = ps.draft.find((b) => b.id === state.selected[page]);
  const selectedId = selected?.id;
  const data: PreviewData = { shopName: me.shopName, sample: preview.sample, resolved, device, accent: state.accent };
  function edit(blocks: Block[], select?: string, clearError?: { blockId: string; field: string }) {
    setAnnouncement(describeChange(ps!.draft, blocks, select));
    dispatch({ type: "edit", page, blocks, select, clearError });
  }

  /** Удаление с холста или из панели: фокус — на соседний блок, чтобы не потеряться на странице. */
  function remove(id: string) {
    const i = ps!.draft.findIndex((b) => b.id === id);
    const next = ps!.draft[i + 1] ?? ps!.draft[i - 1];
    edit(removeBlock(ps!.draft, id), next?.id);
    focusBlock(next?.id);
    setAnnouncement(""); // об удалении скажет уведомление — оно само объявляется читалкой
    toast(describeChange(ps!.draft, removeBlock(ps!.draft, id)), { id: "removed", duration: 6000, action: { label: "Отменить", onClick: () => latestUndo.current() } });
  }

  /** «Отменить» (⌘Z или из уведомления): шаг назад по истории правок страницы. */
  function undo() {
    const prev = state.history[page]?.[(state.history[page]?.length ?? 0) - 1];
    if (!prev) return;
    setAnnouncement(`Отменено. ${describeChange(ps!.draft, prev.blocks)}`.trim());
    dispatch({ type: "undo", page });
  }

  /** Перестановка кнопками: у края кнопка становится недоступной — фокус переходит на блок. */
  function move(id: string, at: number) {
    edit(moveBlock(ps!.draft, id, at), id);
    if (at <= 0 || at >= ps!.draft.length) focusBlock(id);
  }

  /** Вставка нового блока — из списка, перетаскиванием, «+» на холсте; без места — по умолчанию. */
  function insertBlock(type: BlockType, at = insertionPoint(ps!.draft, state.selected[page])) {
    if (!canAdd(ps!.draft, type, page).ok) return;
    const r = addBlock(ps!.draft, type, at, page);
    edit(r.blocks, r.id);
  }

  function drop(at: number) {
    const d = drag.take();
    if (!d) return;
    if (d.kind === "new") insertBlock(d.type, at);
    else edit(moveBlock(ps!.draft, d.id, at), d.id);
  }

  return (
    <div className={s.builder}>
      <BuilderBar
        state={state}
        page={page}
        device={device}
        view={view}
        onDevice={(d) => {
          setDevice(d);
          setView("canvas");
        }}
        onJson={() => setView("json")}
        onDiscard={() => dispatch({ type: "discard", page })}
        onSave={() => void save(page)}
        canPublish={canPublish}
        onPublish={() => void publication.publish()}
      />
      <PublishStatus state={publication.state} dirty={dirty} />
      <p className={ui.srOnly} aria-live="polite">
        {announcement}
      </p>
      <Toaster position="bottom-center" containerAriaLabel="Уведомления" />
      <div className={s.columns}>
        <Palette ps={ps} page={page} drag={drag} onAdd={(t) => insertBlock(t)} />
        {view === "json" ? (
          <PageJson ps={ps} selectedId={selectedId} onSelect={(id) => dispatch({ type: "select", page, id })} />
        ) : (
          <Canvas
            ps={ps}
            page={page}
            data={data}
            products={preview.products}
            onSample={(id) => void pickSample(id)}
            drag={drag}
            selectedId={selectedId}
            onDrop={drop}
            onInsert={insertBlock}
            onSelect={(id) => dispatch({ type: "select", page, id })}
            onMove={move}
            onRemove={remove}
          />
        )}
        <PropsPanel
          ps={ps}
          page={page}
          selected={selected}
          products={preview.products}
          accent={state.accent}
          accentError={state.accentError}
          onAccent={setAccent}
          onChange={(id, key, value) => edit(setProp(ps.draft, id, key, value), undefined, { blockId: id, field: key })}
          onRemove={remove}
          onClose={() => dispatch({ type: "select", page, id: undefined })}
        />
      </div>
    </div>
  );
}

/** Последняя открытая страница конструктора: пока продавец в «Товарах», холст помнит её. */
function useLastBuilderPage(): PageKind {
  const [route] = useRoute();
  const [page, setPage] = useState<PageKind>(route.name === "builder" ? route.page : "catalog");
  if (route.name === "builder" && route.page !== page) setPage(route.page);
  return page;
}

function Loading({ failed, onRetry }: { failed: boolean; onRetry: () => void }) {
  if (!failed) return <p className={ui.muted}>Загружаем страницы витрины…</p>;
  return (
    <div className={ui.stack}>
      <p className={ui.error}>Не удалось загрузить страницы витрины.</p>
      <Button variant="outline" onClick={onRetry}>
        Попробовать ещё раз
      </Button>
    </div>
  );
}
