"use client"

import { cn } from "cn"
import { Pencil } from "lucide-react"
import { useFormatter, useTranslations } from "next-intl"
import { useRef, useState } from "react"
import { flushSync } from "react-dom"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { useUpdateTodo } from "@/features/todos/api/update-todo"
import { DeleteTodo } from "@/features/todos/components/delete-todo"
import { UpdateTodoForm } from "@/features/todos/components/update-todo-form"
import type { components } from "@/types/api"

export function TodoItem({
  todo,
  onDeleted,
}: {
  todo: components["schemas"]["todo.Response"]
  onDeleted?: () => void
}) {
  const t = useTranslations("todos.list")
  const format = useFormatter()
  const toggle = useUpdateTodo()
  const [editing, setEditing] = useState(false)
  const editButton = useRef<HTMLButtonElement>(null)
  const completed = toggle.isPending
    ? (toggle.variables.completed ?? todo.completed)
    : todo.completed

  function stopEditing() {
    flushSync(() => setEditing(false))
    editButton.current?.focus()
  }

  return (
    <li className="flex min-h-15 items-center gap-3 border-b px-4 py-2.5 last:border-0">
      <Checkbox
        checked={completed}
        onCheckedChange={(checked) =>
          toggle.mutate(
            { id: todo.id, completed: checked },
            { onError: () => toast.error(t("toggleFailed")) },
          )
        }
        aria-label={todo.title}
        className="border-muted-foreground/70"
      />
      {editing ? (
        <UpdateTodoForm todo={todo} onDone={stopEditing} />
      ) : (
        <>
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <p
              className={cn(
                "break-words transition-colors",
                completed && "text-muted-foreground line-through",
              )}
            >
              {todo.title}
            </p>
            <p className="text-xs text-muted-foreground">
              <time dateTime={todo.createdAt}>
                {t("added", {
                  date: format.dateTime(new Date(todo.createdAt), {
                    dateStyle: "medium",
                    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone,
                  }),
                })}
              </time>
            </p>
          </div>
          <div className="flex shrink-0 items-center">
            <Button
              ref={editButton}
              variant="ghost"
              size="icon-sm"
              className="text-muted-foreground"
              aria-label={t("edit", { title: todo.title })}
              onClick={() => setEditing(true)}
            >
              <Pencil />
            </Button>
            <DeleteTodo todo={todo} onDeleted={onDeleted} />
          </div>
        </>
      )}
    </li>
  )
}
