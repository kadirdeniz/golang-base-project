"use client"

import { useSearchParams } from "next/navigation"
import { useTranslations } from "next-intl"
import { Fragment } from "react"

import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from "@/components/ui/pagination"

const disabled = {
  "aria-disabled": true,
  className: "pointer-events-none opacity-50",
}

export function TodosPagination({
  page,
  pageCount,
}: {
  page: number
  pageCount: number
}) {
  const t = useTranslations("todos.pagination")
  const searchParams = useSearchParams()
  const pages = Array.from(
    { length: pageCount },
    (_, index) => index + 1,
  ).filter(
    (number) =>
      number === 1 || number === pageCount || Math.abs(number - page) <= 1,
  )

  function link(target: number) {
    const params = new URLSearchParams(searchParams)
    params.set("page", String(target))

    return {
      href: `?${params}`,
      onClick: (event: React.MouseEvent<HTMLAnchorElement>) => {
        if (event.metaKey || event.ctrlKey || event.shiftKey) {
          return
        }
        event.preventDefault()
        window.history.pushState(null, "", event.currentTarget.href)
        window.scrollTo({ top: 0 })
      },
    }
  }

  return (
    <Pagination aria-label={t("label")} className="mx-0 w-auto">
      <PaginationContent>
        <PaginationItem>
          <PaginationPrevious
            text={t("previous")}
            aria-label={t("previousLabel")}
            {...(page > 1 ? link(Math.min(page - 1, pageCount)) : disabled)}
          />
        </PaginationItem>
        {pages.map((number, index) => (
          <Fragment key={number}>
            {number - (pages[index - 1] ?? 0) > 1 && (
              <PaginationItem>
                <PaginationEllipsis />
              </PaginationItem>
            )}
            <PaginationItem>
              <PaginationLink
                {...link(number)}
                isActive={number === page}
                aria-label={t("page", { page: number })}
                className="tabular-nums"
              >
                {number}
              </PaginationLink>
            </PaginationItem>
          </Fragment>
        ))}
        <PaginationItem>
          <PaginationNext
            text={t("next")}
            aria-label={t("nextLabel")}
            {...(page < pageCount ? link(page + 1) : disabled)}
          />
        </PaginationItem>
      </PaginationContent>
    </Pagination>
  )
}
