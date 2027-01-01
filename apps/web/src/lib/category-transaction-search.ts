import type { PowerSearchFilter } from '@astryxdesign/core/PowerSearch'
import { transactionSearchVariables } from '@/lib/transaction-search'

export function categoryTransactionSearchWhere(
  categoryId: string,
  filters: ReadonlyArray<PowerSearchFilter> = [],
) {
  return {
    ...transactionSearchVariables(null, filters).where,
    // Route scope is mandatory, independent of editable URL filters. No
    // date bound is added: the list spans all dates unless the user adds
    // their own date filter.
    categoryID: categoryId,
  }
}
