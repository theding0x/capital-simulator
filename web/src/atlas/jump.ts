import type { MouseEvent } from "react";

/** A click handler that scrolls to the element with this test id and focuses it. The
 *  page's address holds its route, so a plain anchor would leave the Atlas. */
export function jumpTo(testId: string) {
  return (e: MouseEvent) => {
    e.preventDefault();
    const target = document.querySelector<HTMLElement>(`[data-testid="${testId}"]`);
    const calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    target?.scrollIntoView({ block: "center", behavior: calm ? "auto" : "smooth" });
    target?.focus({ preventScroll: true });
  };
}
