import type { ReactNode } from "react";
import "./scroll.css";

export default function StorefrontLayout({ children }: { children: ReactNode }) {
  return <main>{children}</main>;
}
