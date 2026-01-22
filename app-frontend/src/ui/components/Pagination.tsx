type Props = {
  page: number
  totalPages: number
  onPrev: () => void
  onNext: () => void
}

const Pagination = ({ page, totalPages, onPrev, onNext }: Props) => {
  return (
    <div className="pagination">
      <button className="button ghost" onClick={onPrev} disabled={page <= 1}>
        Prev
      </button>
      <div className="helper">
        Page {page} / {totalPages || 1}
      </div>
      <button className="button ghost" onClick={onNext} disabled={totalPages > 0 ? page >= totalPages : true}>
        Next
      </button>
    </div>
  )
}

export default Pagination
