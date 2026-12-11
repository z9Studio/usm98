import type { ReactElement } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

interface Props {
  content: string;
  side?: "top" | "bottom" | "left" | "right";
  children: ReactElement;
}

/** Tooltip around a single interactive element (the element itself is the trigger). */
export function SimpleTooltip({ content, side = "bottom", children }: Props) {
  return (
    <Tooltip>
      <TooltipTrigger render={children} />
      <TooltipContent side={side}>{content}</TooltipContent>
    </Tooltip>
  );
}
