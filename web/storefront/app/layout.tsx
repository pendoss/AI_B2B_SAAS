import type { Metadata } from "next";
import type { ReactNode } from "react";

export const metadata: Metadata = {
  title: "wbsite — сайт-витрина из карточек Wildberries",
  description: "Соберите собственную витрину из карточек своего магазина на Wildberries за несколько минут.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="ru">
      <body style={{ fontFamily: "system-ui", margin: 0 }}>{children}</body>
    </html>
  );
}
