"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { Check, X } from "lucide-react"
import { useTranslations } from "next-intl"
import { useId } from "react"
import { Controller, useForm } from "react-hook-form"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  type CreateTodoInput,
  createTodoInputSchema,
} from "@/features/todos/api/create-todo"
import { useUpdateTodo } from "@/features/todos/api/update-todo"
import { setFieldErrors } from "@/lib/api-client"
import type { components } from "@/types/api"

export function UpdateTodoForm({
  todo,
  onDone,
}: {
  todo: components["schemas"]["todo.Response"]
  onDone: () => void
}) {
  const t = useTranslations("todos")
  const id = useId()
  const updateTodo = useUpdateTodo()
  const form = useForm<CreateTodoInput>({
    resolver: zodResolver(createTodoInputSchema),
    defaultValues: { title: todo.title },
  })

  function onSubmit({ title }: CreateTodoInput) {
    if (title === todo.title) {
      onDone()
      return
    }

    updateTodo.mutate(
      { id: todo.id, title },
      {
        onSuccess: onDone,
        onError: (error) => {
          if (!setFieldErrors(error, form.setError)) {
            toast.error(t("edit.failed"))
          }
        },
      },
    )
  }

  return (
    <form
      onSubmit={form.handleSubmit(onSubmit)}
      noValidate
      className="flex min-w-0 flex-1 items-start gap-1"
    >
      <Controller
        name="title"
        control={form.control}
        render={({ field, fieldState }) => (
          <Field data-invalid={fieldState.invalid} className="flex-1 gap-1">
            <FieldLabel htmlFor={`${id}-title`} className="sr-only">
              {t("edit.label")}
            </FieldLabel>
            <Input
              {...field}
              id={`${id}-title`}
              autoFocus
              autoComplete="off"
              aria-invalid={fieldState.invalid}
              aria-describedby={fieldState.invalid ? `${id}-error` : undefined}
              onKeyDown={(event) => {
                if (event.key === "Escape") {
                  event.preventDefault()
                  onDone()
                }
              }}
            />
            {fieldState.invalid && (
              <FieldError id={`${id}-error`}>
                {t("titleError", { code: fieldState.error?.message ?? "" })}
              </FieldError>
            )}
          </Field>
        )}
      />
      <Button
        type="submit"
        variant="ghost"
        size="icon-sm"
        className="mt-0.5"
        aria-label={t("edit.save")}
        disabled={updateTodo.isPending}
      >
        <Check />
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        className="mt-0.5"
        aria-label={t("edit.cancel")}
        onClick={onDone}
      >
        <X />
      </Button>
    </form>
  )
}
