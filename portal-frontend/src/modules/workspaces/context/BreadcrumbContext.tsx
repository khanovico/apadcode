import { createContext, useContext } from 'react'

export type BreadcrumbItem = { label: string; to: string }

type BreadcrumbContextValue = {
  setBreadcrumbOverride: (items: BreadcrumbItem[] | null) => void
}

export const BreadcrumbContext = createContext<BreadcrumbContextValue | null>(null)

export const useWorkspaceBreadcrumb = () => useContext(BreadcrumbContext)
