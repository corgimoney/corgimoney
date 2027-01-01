import { expect, it } from 'vitest'
import { categoryTransactionSearchWhere } from './category-transaction-search'

it('hard-sets the route category with no date bound by default', () => {
  expect(categoryTransactionSearchWhere('42')).toEqual({ categoryID: '42' })
})

it('keeps the route category mandatory when editable filters target another category or add a date', () => {
  const where = categoryTransactionSearchWhere('42', [
    {
      field: 'category',
      operator: 'is',
      value: {
        type: 'entity_list',
        value: [{ id: '7', label: 'Other category' }],
      },
    },
    {
      field: 'date',
      operator: 'before',
      value: { type: 'date_absolute', unixSeconds: 1735689600 },
    },
  ])
  expect(where.categoryID).toBe('42')
  expect(where.and).toHaveLength(2)
  expect(where.and?.[0]).toEqual({ categoryIDIn: ['7'] })
  expect(where.and?.[1]).toHaveProperty('datetimeLT')
})
