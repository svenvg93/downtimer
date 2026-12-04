import { cn } from "@/lib/utils"
import { Empty, EmptyDescription } from "@/components/ui/empty"
import { ScrollArea } from "@/components/ui/scroll-area"
import { TableCell, TableRow } from "@/components/ui/table"

// ScrollBox scrolls its content once it is taller than maxHeight. The limit
// goes on the viewport: Base UI's viewport is as tall as the root otherwise.
export function ScrollBox({
  className,
  children,
}: {
  className?: string
  children: React.ReactNode
}) {
  return (
    <ScrollArea
      className={cn("[&>[data-slot=scroll-area-viewport]]:max-h-90", className)}
    >
      {children}
    </ScrollArea>
  )
}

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
