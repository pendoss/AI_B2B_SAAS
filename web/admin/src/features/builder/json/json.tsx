import { Button, CodeBlock, Segmented, SegmentedItem } from "@larek/ui";
import { useState } from "react";
import type { PageState } from "../model/builder";
import { compareBlocks, formatJson, pageRequest, type BlockState } from "../model/document";
import { pageTitles, registry } from "../model/registry";
import ui from "../../../shared/ui/ui.module.css";
import s from "./json.module.css";

// Экран «JSON» конструктора: запрос, который уйдёт на сервер при сохранении, и то,
// что сервер хранит сейчас. Нужен, чтобы проверить страницу по блокам, не открывая
// инструменты разработчика.

type Source = "draft" | "saved";

const sources: [Source, string][] = [
  ["draft", "Уйдёт на сервер"],
  ["saved", "Сохранено на сервере"],
];

const stateText: Record<BlockState, string> = { same: "без изменений", changed: "изменён", new: "новый" };

type Props = { ps: PageState; selectedId?: string; onSelect: (id: string) => void };

export function PageJson({ ps, selectedId, onSelect }: Props) {
  const [source, setSource] = useState<Source>("draft");
  const request = pageRequest(ps.id, source === "draft" ? ps.draft : ps.saved);
  const diff = compareBlocks(ps.saved, ps.draft);

  return (
    <section className={s.view} aria-label={`JSON: ${pageTitles[ps.kind]}`}>
      <div>
        <Segmented aria-label="Какой документ показать" value={source} onValueChange={(v) => v && setSource(v as Source)}>
          {sources.map(([s, label]) => (
            <SegmentedItem key={s} value={s}>
              {label}
            </SegmentedItem>
          ))}
        </Segmented>
      </div>

      <p className={ui.small}>
        <code>
          {request.method} {request.path}
        </code>{" "}
        <span className={ui.muted}>{summary(diff)}</span>
      </p>

      <div className={s.table}>
      <table className={s.blocks}>
        <caption className={ui.mutedSmall}>Блоки черновика по порядку</caption>
        <thead>
          <tr>
            <th scope="col">№</th>
            <th scope="col">Блок</th>
            <th scope="col">id</th>
            <th scope="col">type</th>
            <th scope="col">Состояние</th>
          </tr>
        </thead>
        <tbody>
          {diff.rows.map((r) => (
            <tr key={r.id} className={s[r.state]} aria-current={r.id === selectedId ? "true" : undefined}>
              <td>{r.index + 1}</td>
              <td>
                <Button type="button" variant="link" size="sm" className={s.pick} onClick={() => onSelect(r.id)}>
                  {registry[r.type].title}
                </Button>
              </td>
              <td>
                <code>{r.id}</code>
              </td>
              <td>
                <code>{r.type}</code>
              </td>
              <td>{stateText[r.state]}</td>
            </tr>
          ))}
          {diff.rows.length === 0 && (
            <tr>
              <td colSpan={5} className={ui.muted}>
                В черновике нет блоков.
              </td>
            </tr>
          )}
        </tbody>
      </table>
      </div>
      {diff.removed.length > 0 && (
        <p className={ui.small}>
          Удалены из черновика: {diff.removed.map((b) => `${registry[b.type].title} (${b.id})`).join(", ")}.
        </p>
      )}

      {/* tabIndex — чтобы длинный документ можно было прокрутить с клавиатуры */}
      <CodeBlock code={formatJson(request.body)} filename={request.path} className={ui.code} tabIndex={0} role="region" aria-label={source === "draft" ? "Тело запроса сохранения" : "Документ, сохранённый на сервере"} />
    </section>
  );
}

function summary(diff: ReturnType<typeof compareBlocks>): string {
  if (diff.equal) return "Черновик совпадает с сохранённым.";
  const parts: string[] = [];
  const count = (s: BlockState) => diff.rows.filter((r) => r.state === s).length;
  if (count("new")) parts.push(`новых: ${count("new")}`);
  if (count("changed")) parts.push(`изменённых: ${count("changed")}`);
  if (diff.removed.length) parts.push(`удалённых: ${diff.removed.length}`);
  if (diff.reordered) parts.push("порядок изменён");
  return `Черновик отличается от сохранённого — ${parts.join(", ")}.`;
}
