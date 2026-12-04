import { cn } from "@/lib/utils"
import { Empty, EmptyDescription } from "@/components/ui/empty"
import { ScrollArea } from "@/components/ui/scroll-area"
import { TableCell, TableRow } from "@/components/ui/table"

// ScrollBox scrolls its content once it is taller than a maximum height. The
// limit goes on the viewport: Base UI's viewport is as tall as the root
// otherwise. With fill, it takes the rest of a fixed-height card instead
// (see fixedCard below).
export function ScrollBox({
  className,
  fill = false,
  children,
}: {
  className?: string
  fill?: boolean
  children: React.ReactNode
}) {
  return (
    <ScrollArea
      className={cn(
        fill
          ? "min-h-0 flex-1"
          : "[&>[data-slot=scroll-area-viewport]]:max-h-90",
        className
      )}
    >
      {children}
    </ScrollArea>
  )
}

// fixedCard and cardBody give a card a fixed height whose list scrolls:
// <Card className={fixedCard}> … <CardContent className={cardBody}>
//   <ScrollBox fill>…</ScrollBox>
export const fixedCard = "h-96"
export const cardBody = "flex min-h-0 flex-1 flex-col"

// EmptyRow is the single row a table shows when it has nothing to list.
export function EmptyRow({
  colSpan,
  children,
}: {
  colSpan: number
  children: React.ReactNode
}) {
  return (
    <TableRow className="hover:bg-transparent">
      <TableCell colSpan={colSpan}>
        <Empty className="p-4">
          <EmptyDescription>{children}</EmptyDescription>
        </Empty>
      </TableCell>
    </TableRow>
  )
}
