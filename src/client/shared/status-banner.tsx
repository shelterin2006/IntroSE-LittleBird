import type { ReactNode } from "react";

export type BannerKind = "info" | "success" | "error" | "warning";

interface Props {
  kind: BannerKind;
  children: ReactNode;
}

/** Announces loading, success, warning and error states to assistive technology. */
export function StatusBanner({ kind, children }: Props) {
  const role = kind === "error" ? "alert" : "status";
  return (
    <div className={`banner banner-${kind}`} role={role}>
      {children}
    </div>
  );
}
