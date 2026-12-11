import { memo, type ComponentType, type NamedExoticComponent } from "react";

/** Wrap a component so every real render (function body execution) increments a counter.
 *  Preserves React.memo + custom compare, so memo bugs are still observable. */
export function countRenders<P extends object>(Comp: ComponentType<P> | NamedExoticComponent<P>, counter: { n: number }) {
  const anyComp = Comp as any;
  const isMemo = anyComp.$$typeof === Symbol.for("react.memo");
  const inner: (p: P) => any = isMemo ? anyComp.type : anyComp;
  if (typeof inner !== "function") throw new Error("countRenders: only function / memo(function) components");
  const Counted = (props: P) => { counter.n++; return inner(props); };
  Counted.displayName = `Counted(${inner.name || "Anonymous"})`;
  return isMemo ? memo(Counted, anyComp.compare ?? undefined) : Counted;
}
