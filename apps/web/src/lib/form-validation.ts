import formErrorStyles from '@/components/form-error.module.css'
import { useToast } from '@astryxdesign/core/Toast'

type FieldMetaLike = Record<
  string,
  { errors?: readonly ({ message?: string } | undefined)[] } | undefined
>

/** First human validation message across a TanStack Form's field meta. */
export function firstFieldErrorMessage(
  fieldMeta: FieldMetaLike,
): string | undefined {
  for (const meta of Object.values(fieldMeta)) {
    const message = meta?.errors?.find((error) => error?.message)?.message
    if (message) return message
  }
  return undefined
}

/**
 * Validation feedback without layout shift: the invalid field highlights in
 * place (aria-invalid + error styling on the control itself), and the
 * specific message goes to a top toast instead of an inline box that would
 * push the rest of the form down. Repeated failed saves overwrite the same
 * toast (uniqueID) rather than stacking.
 */
export function useInvalidSubmitToast() {
  const showToast = useToast()
  return (message: string) => {
    showToast({
      type: 'error',
      body: message,
      uniqueID: 'form-validation',
      collisionBehavior: 'overwrite',
      isAutoHide: true,
      autoHideDuration: 4000,
    })
    // Focus + shake the first invalid field once it has rendered its
    // invalid state. Transform-only animation: no layout shift.
    requestAnimationFrame(() => {
      const first = document.querySelector<HTMLElement>('[aria-invalid="true"]')
      if (!first) return
      first.focus({ preventScroll: false })
      first.classList.remove(formErrorStyles.shake)
      // Restart the animation on repeated failed saves.
      void first.offsetWidth
      first.classList.add(formErrorStyles.shake)
      first.addEventListener(
        'animationend',
        () => first.classList.remove(formErrorStyles.shake),
        { once: true },
      )
    })
  }
}
