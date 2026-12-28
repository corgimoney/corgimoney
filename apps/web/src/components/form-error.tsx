import type { ReactNode } from 'react'

/**
 * Formerly rendered an Astryx FieldStatus box under the field, which shoved
 * everything below it down when an error appeared. Errors now highlight the
 * field in place and surface via useInvalidSubmitToast
 * (@/lib/form-validation), so this renders nothing and exists only to keep
 * call sites stable.
 */
export function FormError(_props: {
  errors?: readonly ({ message?: string } | undefined)[]
  children?: ReactNode
  id?: string
}) {
  return null
}
