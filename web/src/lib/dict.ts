import { useQuery } from "@tanstack/react-query"

import { fetchDictItems } from "@/api/dict"
import type { DictTypeCode } from "@/types/dict"

export function useDictionary(type: DictTypeCode, includeDisabled = false) {
  const query = useQuery({
    queryKey: ["dict", type, includeDisabled],
    queryFn: () => fetchDictItems(type, { includeDisabled }),
    staleTime: 5 * 60 * 1000,
  })

  const items = query.data ?? []
  const map = new Map(items.map((item) => [item.itemValue, item]))
  const labelOf = (value?: string | null) => {
    if (!value) return "—"
    return map.get(value)?.itemLabel ?? value
  }
  const colorOf = (value?: string | null) => (value ? map.get(value)?.color : null) ?? null
  const options = items
    .filter((item) => item.status === 1)
    .map((item) => ({ value: item.itemValue, label: item.itemLabel }))

  return { ...query, items, labelOf, colorOf, options }
}
