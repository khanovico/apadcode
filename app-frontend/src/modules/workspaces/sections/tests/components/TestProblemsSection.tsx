import { useMemo, useState } from 'react'
import Icon from '@ui/components/Icon'
import Input from '@ui/components/Input'
import Modal from '@ui/components/Modal'
import Button from '@ui/components/Button'
import Drawer from '@ui/components/Drawer'
import Checkbox from '@ui/components/Checkbox'
import IconButton from '@ui/components/IconButton'
import type { Problem } from '@modules/workspaces/api'
import ProblemPreview from '@modules/workspaces/sections/problems/components/ProblemPreview'

type Props = {
  selectedProblems: Problem[]
  allProblems: Problem[]
  isLoading: boolean
  isReadOnly: boolean
  onAddProblems: (ids: string[]) => void
  onMoveProblem: (index: number, direction: number) => void
  onRemoveProblem: (id: string) => void
}

const TestProblemsSection = ({
  selectedProblems,
  allProblems,
  isLoading,
  isReadOnly,
  onAddProblems,
  onMoveProblem,
  onRemoveProblem,
}: Props) => {
  const [libraryOpen, setLibraryOpen] = useState(false)
  const [librarySelection, setLibrarySelection] = useState<string[]>([])
  const [librarySearch, setLibrarySearch] = useState('')
  const [previewId, setPreviewId] = useState<string | null>(null)

  const selectedIdSet = useMemo(() => new Set(selectedProblems.map((problem) => problem.id)), [selectedProblems])
  const filteredProblems = useMemo(() => {
    const query = librarySearch.trim().toLowerCase()
    if (!query) return allProblems
    return allProblems.filter((problem) => {
      const tags = problem.tags?.join(' ') || ''
      return `${problem.title} ${problem.difficulty} ${tags}`.toLowerCase().includes(query)
    })
  }, [allProblems, librarySearch])
  const previewProblem = useMemo(
    () => allProblems.find((problem) => problem.id === previewId) || null,
    [allProblems, previewId],
  )
  const closePreview = () => setPreviewId(null)

  const openPreview = (id: string) => {
    setPreviewId(id)
  }

  const handleLibraryInteract = () => {
    if (previewId) closePreview()
  }

  const closeLibrary = () => {
    setLibraryOpen(false)
    setLibrarySelection([])
    setLibrarySearch('')
    closePreview()
  }

  const toggleLibrary = () => {
    if (isReadOnly) return
    setLibraryOpen((prev) => {
      const next = !prev
      if (!next) {
        setLibrarySelection([])
        setLibrarySearch('')
        closePreview()
      }
      return next
    })
  }

  const toggleLibrarySelection = (id: string) => {
    if (isReadOnly) return
    if (selectedIdSet.has(id)) return
    setLibrarySelection((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]))
  }

  const handleAddSelected = () => {
    if (librarySelection.length === 0) return
    onAddProblems(librarySelection)
    closeLibrary()
  }

  return (
    <section className="test-section">
      <div className="test-section-header">
        <div>
          <h3>Problems</h3>
          <p className="helper">Pick problems and order them for the session.</p>
        </div>
        <Button variant="primary" className="small" onClick={toggleLibrary} disabled={isReadOnly}>
          {libraryOpen ? 'Close' : 'Add problem'}
        </Button>
      </div>
      <Modal
        open={libraryOpen}
        onClose={closeLibrary}
        ariaLabel="Add problems"
        className="problem-library-modal-card"
        bodyClassName="problem-library-body"
        header={
          <div className="problem-library-header" onMouseDown={handleLibraryInteract}>
            <div className="problem-library-header-main">
              <div className="eyebrow">Problem library</div>
              <h3 style={{ margin: '6px 0' }}>Select problems</h3>
              <p className="helper">Pick problems to include in this test.</p>
            </div>
            <div className="problem-library-actions">
              <Button
                variant="primary"
                className="small"
                onClick={handleAddSelected}
                disabled={isReadOnly || librarySelection.length === 0}
              >
                Add selected
              </Button>
              <Button variant="ghost" className="small" onClick={closeLibrary}>
                Close
              </Button>
            </div>
          </div>
        }
      >
        <div className="problem-library-toolbar" onMouseDown={handleLibraryInteract}>
          <Input
            type="search"
            placeholder="Filter problems..."
            value={librarySearch}
            onChange={(event) => setLibrarySearch(event.target.value)}
          />
          <div className="problem-library-meta">
            <span className="helper">{filteredProblems.length} results</span>
            <span className="helper">{librarySelection.length} selected</span>
          </div>
        </div>
        <div className="problem-library-list" onMouseDown={handleLibraryInteract}>
          {isLoading ? (
            <div className="helper">Loading problems...</div>
          ) : allProblems.length === 0 ? (
            <div className="helper">No problems available.</div>
          ) : filteredProblems.length === 0 ? (
            <div className="helper">No problems match that filter.</div>
          ) : (
            filteredProblems.map((problem) => {
              const isSelected = selectedIdSet.has(problem.id)
              const isChecked = isSelected || librarySelection.includes(problem.id)
              return (
                <div
                  key={problem.id}
                  className={`problem-library-row ${previewId === problem.id ? 'active' : ''}`}
                  onClick={() => toggleLibrarySelection(problem.id)}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' || event.key === ' ') {
                      event.preventDefault()
                      toggleLibrarySelection(problem.id)
                    }
                  }}
                >
                  <div
                    className="problem-library-checkbox"
                    onMouseDown={(event) => event.stopPropagation()}
                    onClick={(event) => event.stopPropagation()}
                  >
                    <Checkbox
                      checked={isChecked}
                      onChange={() => toggleLibrarySelection(problem.id)}
                      disabled={isReadOnly || isSelected}
                    />
                  </div>
                  <div className="problem-library-info">
                    <div className="problem-library-title">{problem.title}</div>
                    <div className="problem-library-row-meta">
                      {problem.difficulty} · {problem.timeLimitMinutes} min
                    </div>
                  </div>
                  <div
                    className="problem-library-row-actions"
                    onMouseDown={(event) => event.stopPropagation()}
                    onClick={(event) => event.stopPropagation()}
                  >
                    {isSelected ? <span className="chip subtle">Added</span> : null}
                    <IconButton
                      icon={<Icon name="preview" />}
                      label="Preview problem"
                      variant="ghost"
                      className="icon-button-plain"
                      onClick={() => openPreview(problem.id)}
                    />
                  </div>
                </div>
              )
            })
          )}
        </div>
      </Modal>
      <Drawer
        open={!!previewProblem}
        onClose={closePreview}
        modal={false}
        className={`problem-preview-drawer${libraryOpen ? ' is-dimmed' : ''}`}
        bodyClassName="problem-preview-drawer-body"
      >
        {previewProblem ? (
          <div className="problem-preview-shell">
            <div className="problem-preview-content">
              <div className="problem-preview-actions">
                <Button variant="ghost" className="small" onClick={closePreview}>
                  Close
                </Button>
              </div>
              <ProblemPreview
                title={previewProblem.title}
                difficulty={previewProblem.difficulty}
                timeLimit={previewProblem.timeLimitMinutes}
                tags={previewProblem.tags}
                description={previewProblem.description || ''}
                inputSpec={previewProblem.inputSpec || ''}
                outputSpec={previewProblem.outputSpec || ''}
                constraints={previewProblem.constraints || ''}
                samples={(previewProblem.samples || []).map((sample) => ({ in: sample.input, out: sample.output }))}
              />
            </div>
          </div>
        ) : null}
      </Drawer>
      <div className="test-problem-list">
        {selectedProblems.length === 0 ? (
          <div className="helper">No problems selected yet.</div>
        ) : (
          selectedProblems.map((problem, index) => (
            <div key={problem.id} className="test-problem-row">
              <div className="test-problem-body">
                <div className="test-problem-title">
                  {index + 1}. {problem.title}
                </div>
                <div className="helper">
                  {problem.difficulty} - {problem.timeLimitMinutes} min
                </div>
                <div className="problem-language-list">
                  {problem.languages && problem.languages.length ? (
                    problem.languages.map((lang) => (
                      <span key={lang} className="chip subtle">
                        {lang}
                      </span>
                    ))
                  ) : (
                    <span className="helper">No languages set.</span>
                  )}
                </div>
              </div>
              <div className="test-problem-actions">
                <IconButton
                  icon={<Icon name="chevron-up" />}
                  label="Move up"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onMoveProblem(index, -1)}
                  disabled={isReadOnly || index === 0}
                />
                <IconButton
                  icon={<Icon name="chevron-down" />}
                  label="Move down"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onMoveProblem(index, 1)}
                  disabled={isReadOnly || index === selectedProblems.length - 1}
                />
                <IconButton
                  icon={<Icon name="trash" />}
                  label="Remove problem"
                  variant="ghost"
                  className="icon-button-plain"
                  onClick={() => onRemoveProblem(problem.id)}
                  disabled={isReadOnly}
                />
              </div>
            </div>
          ))
        )}
      </div>
    </section>
  )
}

export default TestProblemsSection
