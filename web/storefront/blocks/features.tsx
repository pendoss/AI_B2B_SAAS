import s from "./features.module.css";
import { list, str } from "./props";
import type { BlockProps } from "./types";

export type Feature = { title: string; text: string };

export function Features({ block: { props } }: BlockProps) {
  return (
    <section>
      {str(props, "heading") && <h2>{str(props, "heading")}</h2>}
      <ul className={s.list}>
        {list<Feature>(props, "items").map((f, i) => (
          <li key={i} className={s.card}>
            <h3>{f.title}</h3>
            {f.text && <p>{f.text}</p>}
          </li>
        ))}
      </ul>
    </section>
  );
}
