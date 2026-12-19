import { list, num } from "./props";
import s from "./specs.module.css";
import type { BlockProps } from "./types";

export function ProductSpecs({ block: { props, data } }: BlockProps) {
  const items = list<{ name: string; value: string }>(data, "items").slice(0, num(props, "limit", 20)); // 20 — как у нового блока в конструкторе
  return (
    <section>
      <h2>Характеристики</h2>
      <dl className={s.specs}>
        {items.map((i) => (
          <div key={i.name}>
            <dt>{i.name}</dt>
            <dd>{i.value}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
