import { cn } from "@/lib/utils"
import { ScrollArea } from "@/components/ui/scroll-area"

// ScrollBox scrolls a table or list in the rest of a card with a fixed height:
// <Card className={fixedCard}> … <CardContent className={cardBody}>
//   <ScrollBox>…</ScrollBox>
// A table's header stays at the top while scrolling; for that the table's own
// wrapper must not be a scroll container itself, so the box takes over its
// overflow.
export function ScrollBox({
  className,
  children,
}: {
  className?: string
  children: React.ReactNode
}) {
  return (
    <ScrollArea
      className={cn(
        "min-h-0 flex-1",
        "[&_[data-slot=table-container]]:overflow-visible",
        "[&_thead]:sticky [&_thead]:top-0 [&_thead]:z-10 [&_thead]:bg-card",
        // the header row's border scrolls away with border-collapse; draw it on the cells
        "[&_th]:shadow-[inset_0_-1px_0_var(--color-border)] [&_thead_tr]:border-b-0",
        className
      )}
    >
      {children}
    </ScrollArea>
  )
}

// fixedCard is the height of the IP changes and event log cards, which sit
// side by side; the outages card is taller (see outages-card.tsx).
export const fixedCard = "h-96"
export const cardBody = "flex min-h-0 flex-1 flex-col"
