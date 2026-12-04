import { Empty, EmptyDescription } from "@/components/ui/empty"
import { TableCell, TableRow } from "@/components/ui/table"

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
