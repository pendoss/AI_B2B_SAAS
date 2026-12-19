import { paragraphs, str } from "./props";
import s from "./text.module.css";
import type { BlockProps } from "./types";

/** Абзацы с переносами строк, как их ввёл продавец. */
export function Paragraphs({ text }: { text: string }) {
  return paragraphs(text).map((p, i) => (
    <p key={i} className={s.paragraph}>
      {p}
    </p>
  ));
}

export function Text({ block: { props } }: BlockProps) {
  return (
    <section className={str(props, "align") === "center" ? s.center : undefined}>
      {str(props, "heading") && <h2>{str(props, "heading")}</h2>}
      <Paragraphs text={str(props, "body")} />
    </section>
  );
}
