export const TAG_NAME_MAX_LENGTH = 50

/**
 * Canonical tag name for user input, or null when it cannot be a tag.
 * A leading # is display-only and stripped; the name itself is one word
 * with no whitespace or #, at most 50 characters.
 */
export function normalizeTagName(raw: string): string | null {
  const name = raw.trim().replace(/^#+/u, '')
  if (!name) return null
  if (/[\s#]/u.test(name)) return null
  if (Array.from(name).length > TAG_NAME_MAX_LENGTH) return null
  return name
}

export const tagKey = (name: string) =>
  name.normalize('NFKC').toLocaleLowerCase()

/** Dedupe case-insensitively, keeping the first spelling of each tag. */
export function dedupeTagNames(names: readonly string[]): string[] {
  const seen = new Set<string>()
  const result: string[] = []
  for (const name of names) {
    const key = tagKey(name)
    if (seen.has(key)) continue
    seen.add(key)
    result.push(name)
  }
  return result
}

type TagConnection = {
  readonly edges?: ReadonlyArray<
    | {
        readonly node?: { readonly name: string } | null | undefined
      }
    | null
    | undefined
  > | null
} | null

/** Tag names (without #) from a Transaction.tags Relay connection. */
export function transactionTagNames(tags: TagConnection): string[] {
  return (tags?.edges ?? []).flatMap((edge) =>
    edge?.node ? [edge.node.name] : [],
  )
}
