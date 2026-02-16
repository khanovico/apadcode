import { ReactNode } from 'react'
import LoadingState from '@ui/components/LoadingState'

export type Column<T> = {
  key: string
  label: ReactNode
  render?: (row: T) => ReactNode
  align?: 'left' | 'right' | 'center'
  width?: string
  sortable?: boolean
}

type TableProps<T> = {
  columns: Column<T>[]
  rows: T[]
  emptyMessage?: string
  loading?: boolean
  onRowClick?: (row: T) => void
  sortKey?: string
  sortDir?: 'asc' | 'desc'
  onSort?: (key: string) => void
}

function Table<T>({
  columns,
  rows,
  emptyMessage = 'No data',
  loading,
  onRowClick,
  sortKey,
  sortDir = 'asc',
  onSort,
}: TableProps<T>) {
  return (
    <div className="table-wrapper">
      <div className="table-scroll">
        <table className="data-table">
          <thead>
            <tr>
              {columns.map((col) => {
                const isSorted = sortKey === col.key
                const direction = isSorted ? sortDir : undefined
                return (
                  <th
                    key={col.key}
                    style={{ width: col.width, textAlign: col.align || 'left' }}
                    className={col.sortable && onSort ? 'sortable' : undefined}
                    onClick={col.sortable && onSort ? () => onSort(col.key) : undefined}
                  >
                    <span className="th-label">
                      {col.label}
                      {col.sortable && onSort ? (
                        <span className={`sort-indicator ${direction ?? ''}`}>
                          {isSorted ? (sortDir === 'asc' ? '▲' : '▼') : '↕'}
                        </span>
                      ) : null}
                    </span>
                  </th>
                )
              })}
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={columns.length}>
                  <LoadingState message="Loading..." variant="inline" className="loading-state-table" />
                </td>
              </tr>
            ) : rows.length === 0 ? (
              <tr>
                <td colSpan={columns.length} className="helper">
                  {emptyMessage}
                </td>
              </tr>
            ) : (
              rows.map((row, idx) => (
                <tr
                  key={idx}
                  className={onRowClick ? 'clickable-row' : undefined}
                  onClick={onRowClick ? () => onRowClick(row) : undefined}
                >
                  {columns.map((col) => (
                    <td key={col.key} style={{ textAlign: col.align || 'left' }}>
                      {col.render ? col.render(row) : (row as any)[col.key]}
                    </td>
                  ))}
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default Table
