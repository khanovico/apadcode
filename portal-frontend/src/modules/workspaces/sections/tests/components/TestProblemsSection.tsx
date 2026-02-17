import { useMemo, useState } from 'react'
import Icon from '@ui/components/Icon'
import Input from '@ui/components/Input'
import Modal from '@ui/components/Modal'
import Button from '@ui/components/Button'
import Drawer from '@ui/components/Drawer'
import Checkbox from '@ui/components/Checkbox'
import Dropdown from '@ui/components/Dropdown'
import IconButton from '@ui/components/IconButton'
import LoadingState from '@ui/components/LoadingState'
import type { Problem } from '@modules/workspaces/api'
import ProblemPreview from '@modules/workspaces/sections/problems/components/ProblemPreview'

type Props = {
  selectedProblems: Problem[]
  allProblems: Problem[]
  maxProblemsPerTest: number
  isLoading: boolean
  isReadOnly: boolean
  onAddProblems: (ids: string[]) => void
  onMoveProblem: (index: number, direction: number) => void
  onRemoveProblem: (id: string) => void
}

const TestProblemsSection = ({
  selectedProblems,
  allProblems,
  maxProblemsPerTest,
  isLoading,
  isReadOnly,
  onAddProblems,
  onMoveProblem,
  onRemoveProblem,
}: Props) => {
  const [libraryOpen, setLibraryOpen] = useState(false)
  const [librarySelection, setLibrarySelection] = useState<string[]>([])
  const [librarySearch, setLibrarySearch] = useState('')
  const [difficultyFilter, setDifficultyFilter] = useState('')
  const [minMinutes, setMinMinutes] = useState('')
  const [maxMinutes, setMaxMinutes] = useState('')
  const [previewId, setPreviewId] = useState<string | null>(null)

  const selectedIdSet = useMemo(() => new Set(selectedProblems.map((problem) => problem.id)), [selectedProblems])
  const hasProblemLimit = maxProblemsPerTest > 0
  const remainingSlots = hasProblemLimit ? Math.max(0, maxProblemsPerTest - selectedProblems.length) : null
  const reachedProblemLimit = remainingSlots === 0 && hasProblemLimit
  const selectionLimitReached = remainingSlots !== null && librarySelection.length >= remainingSlots
  const difficultyOptions = useMemo(() => {
    const unique = Array.from(new Set(allProblems.map((problem) => problem.difficulty).filter(Boolean)))
    unique.sort()
    return [{ label: 'All', value: '' }, ...unique.map((value) => ({ label: value, value }))]
  }, [allProblems])
  const filteredProblems = useMemo(() => {
    const query = librarySearch.trim().toLowerCase()
    const minValue = minMinutes ? Number(minMinutes) : null
    const maxValue = maxMinutes ? Number(maxMinutes) : null
    return allProblems.filter((problem) => {
      const tags = problem.tags?.join(' ') || ''
      const matchesSearch = !query || `${problem.title} ${problem.difficulty} ${tags}`.toLowerCase().includes(query)
      const matchesDifficulty = !difficultyFilter || problem.difficulty === difficultyFilter
      const matchesMin = minValue === null || problem.timeLimitMinutes >= minValue
      const matchesMax = maxValue === null || problem.timeLimitMinutes <= maxValue
      return matchesSearch && matchesDifficulty && matchesMin && matchesMax
    })
  }, [allProblems, difficultyFilter, librarySearch, maxMinutes, minMinutes])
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
    setDifficultyFilter('')
    setMinMinutes('')
    setMaxMinutes('')
    closePreview()
  }

  const toggleLibrary = () => {
    if (isReadOnly || reachedProblemLimit) return
    setLibraryOpen((prev) => {
      const next = !prev
      if (!next) {
        setLibrarySelection([])
        setLibrarySearch('')
        setDifficultyFilter('')
        setMinMinutes('')
        setMaxMinutes('')
        closePreview()
      }
      return next
    })
  }

  const toggleLibrarySelection = (id: string) => {
    if (isReadOnly) return
    if (selectedIdSet.has(id)) return
    setLibrarySelection((prev) => {
      if (prev.includes(id)) {
        return prev.filter((item) => item !== id)
      }
      if (remainingSlots !== null && selectedProblems.length + prev.length >= maxProblemsPerTest) {
        return prev
      }
      return [...prev, id]
    })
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
          <p className="helper">
            Pick problems and order them for the session.
            {hasProblemLimit ? ` ${selectedProblems.length}/${maxProblemsPerTest} selected.` : ''}
          </p>
        </div>
        <Button
          variant="primary"
          className="small"
          onClick={toggleLibrary}
          disabled={isReadOnly || reachedProblemLimit}
          title={reachedProblemLimit ? `Maximum ${maxProblemsPerTest} problems per test reached.` : undefined}
        >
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
              <h3 style={{ margin: '0' }}>Select problems</h3>
              <span className="helper">
                {librarySelection.length} selected
                {remainingSlots !== null ? ` · ${Math.max(0, remainingSlots - librarySelection.length)} slots left` : ''}
              </span>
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
          <div className="problem-library-filter">
            <span className="helper">Difficulty</span>
            <Dropdown
              value={difficultyFilter}
              options={difficultyOptions}
              placeholder="All"
              onChange={setDifficultyFilter}
            />
          </div>
          <div className="problem-library-filter">
            <span className="helper">Time (min)</span>
            <div className="problem-library-range">
              <Input
                type="number"
                min={0}
                placeholder="Min"
                value={minMinutes}
                onChange={(event) => setMinMinutes(event.target.value)}
              />
              <span className="helper">–</span>
              <Input
                type="number"
                min={0}
                placeholder="Max"
                value={maxMinutes}
                onChange={(event) => setMaxMinutes(event.target.value)}
              />
            </div>
          </div>
        </div>
        <div className="problem-library-list" onMouseDown={handleLibraryInteract}>
          {isLoading ? (
            <LoadingState message="Loading problems..." variant="inline" />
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
                      disabled={
                        isReadOnly || isSelected || (selectionLimitReached && !librarySelection.includes(problem.id))
                      }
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
                    problem.languages
                      .filter((lang) => lang.language && lang.code)
                      .map((lang) => (
                        <span key={lang.language} className="chip subtle">
                          {lang.language}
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
