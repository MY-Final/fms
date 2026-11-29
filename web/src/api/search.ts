import { api } from "./http"

export type SearchItem = {
  id: string
  title: string
  subtitle?: string
  url: string
}

export type SearchGroup = {
  module: string
  label: string
  items: SearchItem[]
}

export type SearchResult = {
  keyword: string
  total: number
  groups: SearchGroup[]
}

export function globalSearch(keyword: string, limit = 5) {
  return api.get<SearchResult>("/search", {
    params: { keyword, limit },
  })
}
