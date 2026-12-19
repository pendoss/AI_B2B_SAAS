import s from "./missing.module.css";

// Неизвестный адрес, черновик или снятая с публикации витрина.
export default function Unavailable() {
  return (
    <div className={s.missing}>
      <h1>Витрина недоступна</h1>
      <p>Магазин ещё не опубликовал витрину или снял её с публикации.</p>
      <p>
        <a href="/">wbsite — витрины магазинов Wildberries</a>
      </p>
    </div>
  );
}
