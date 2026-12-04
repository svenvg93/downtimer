import { useState } from "react"
import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Pagination,
  PaginationContent,
  PaginationItem,
} from "@/components/ui/pagination"

// usePage splits a list into pages of size items and remembers the page. The
// lists are newest first and only grow, so the page stays where the user put
// it; it is clamped in case a list gets shorter (e.g. after a restart).
export function usePage<T>(items: T[], size: number) {
  const [page, setPage] = useState(0)
  const pages = Math.max(1, Math.ceil(items.length / size))
  const current = Math.min(page, pages - 1)
  const first = current * size
  return {
    rows: items.slice(first, first + size),
    pager: {
      first,
      shown: Math.min(size, items.length - first),
      total: items.length,
      page: current,
      pages,
      setPage,
    },
  }
}

export type PagerState = ReturnType<typeof usePage>["pager"]

// Pager shows "Showing x–y of n" and Previous/Next. It renders nothing when
// everything fits on one page.
export function Pager({
  first,
  shown,
  total,
  page,
  pages,
  setPage,
  className,
}: PagerState & { className?: string }) {
  if (pages <= 1) return null
  return (
    <div
      className={cn(
        "flex flex-wrap items-center justify-between gap-2 pt-3 text-sm text-muted-foreground",
        className
      )}
    >
      <span className="tabular-nums">
        Showing {first + 1}–{first + shown} of {total}
      </span>
      <Pagination className="mx-0 w-auto">
        <PaginationContent className="gap-2">
          <PaginationItem>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setPage(page - 1)}
              disabled={page === 0}
              aria-label="Previous page (newer)"
            >
              <ChevronLeftIcon data-icon="inline-start" />
              Previous
            </Button>
          </PaginationItem>
          <PaginationItem className="tabular-nums">
            Page {page + 1} of {pages}
          </PaginationItem>
          <PaginationItem>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setPage(page + 1)}
              disabled={page >= pages - 1}
              aria-label="Next page (older)"
            >
              Next
              <ChevronRightIcon data-icon="inline-end" />
            </Button>
          </PaginationItem>
        </PaginationContent>
      </Pagination>
    </div>
  )
}
