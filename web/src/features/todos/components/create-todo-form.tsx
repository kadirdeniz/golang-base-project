"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { Plus } from "lucide-react"
import { useTranslations } from "next-intl"
import { Controller, useForm } from "react-hook-form"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  type CreateTodoInput,
  createTodoInputSchema,
  useCreateTodo,
} from "@/features/todos/api/create-todo"
import { setFieldErrors } from "@/lib/api-client"

export function CreateTodoForm() {
  const t = useTranslations("todos")
  const createTodo = useCreateTodo()
  const form = useForm<CreateTodoInput>({
    resolver: zodResolver(createTodoInputSchema),
    defaultValues: { title: "" },
  })

  function onSubmit(values: CreateTodoInput) {
    createTodo.mutate(values, {
      onSuccess: () => form.reset(),
      onError: (error) => {
        if (!setFieldErrors(error, form.setError)) {
          toast.error(t("create.failed"))
        }
      },
    })
  }

  return (
    <form onSubmit={form.handleSubmit(onSubmit)} noValidate>
      <Controller
        name="title"
        control={form.control}
        render={({ field, fieldState }) => (
          <Field data-invalid={fieldState.invalid}>
            <FieldLabel htmlFor="create-todo-title" className="sr-only">
              {t("create.label")}
            </FieldLabel>
            <div className="flex gap-2">
              <Input
                {...field}
                id="create-todo-title"
                placeholder={t("create.placeholder")}
                autoComplete="off"
                aria-invalid={fieldState.invalid}
                aria-describedby={
                  fieldState.invalid ? "create-todo-title-error" : undefined
                }
                className="h-10 md:text-base"
              />
              <Button
                type="submit"
                size="lg"
                className="h-10 px-4"
                disabled={createTodo.isPending}
              >
                <Plus data-icon="inline-start" />
                {t("create.submit")}
              </Button>
            </div>
            {fieldState.invalid && (
              <FieldError id="create-todo-title-error">
                {t("titleError", { code: fieldState.error?.message ?? "" })}
              </FieldError>
            )}
          </Field>
        )}
      />
    </form>
  )
}
