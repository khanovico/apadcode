import { useEffect, useMemo, useState } from 'react'
import type { Problem, TestTemplate, WorkspaceMembership } from '@modules/workspaces/api'
import { workspaceApi } from '@modules/workspaces/api'
import Input from '@ui/components/Input'
import Icon from '@ui/components/Icon'
import LoadingState from '@ui/components/LoadingState'

type Props = {
  tests: TestTemplate[]
  loading: boolean
  selectedTestId: string | null
  onSelectTest: (testId: string | null) => void
  workspaceId: string
}

const ResultsSidebar = ({ tests, loading, selectedTestId, onSelectTest, workspaceId }: Props) => {
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [problemsMap, setProblemsMap] = useState<Map<string, Problem>>(new Map())

  // Fetch all problems for all tests
  useEffect(() => {
    if (!workspaceId || tests.length === 0) return

    const problemIds = new Set<string>()
    tests.forEach((test) => {
      test.problemIds?.forEach((id) => problemIds.add(id))
    })

    if (problemIds.size === 0) return

    // Fetch all problems in parallel
    Promise.all(
      Array.from(problemIds).map((id) =>
        workspaceApi
          .getProblem(workspaceId, id)
          .then((problem) => ({ id, problem }))
          .catch(() => null),
      ),
    ).then((results) => {
      const map = new Map<string, Problem>()
      results.forEach((result) => {
        if (result) {
          map.set(result.id, result.problem)
        }
      })
      setProblemsMap(map)
    })
  }, [workspaceId, tests])

  const filteredTests = useMemo(() => {
    if (!search.trim()) return tests
    const query = search.trim().toLowerCase()
    return tests.filter((test) => test.name.toLowerCase().includes(query))
  }, [tests, search])

  const getTestDuration = (test: TestTemplate) => {
    if (!test.problemIds || test.problemIds.length === 0) return 0
    return test.problemIds.reduce((sum, id) => {
      const problem = problemsMap.get(id)
      return sum + (problem?.timeLimitMinutes || 0)
    }, 0)
  }

  return (
    <aside className="results-sidebar">
      <div className="results-sidebar-header">
        <h4 style={{ margin: '0' }}>Tests</h4>
      </div>
      <div className="results-sidebar-search">
        <Input
          type="search"
          placeholder="Search tests"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              setSearch(searchInput)
            }
          }}
          className="small"
          action={{
            label: <Icon name="search" />,
            onClick: () => setSearch(searchInput),
            disabled: searchInput === search,
            ariaLabel: 'Search',
          }}
        />
      </div>
      <div className="results-sidebar-list">
        {loading ? (
          <LoadingState message="Loading tests..." variant="inline" />
        ) : filteredTests.length === 0 ? (
          <div className="helper">No tests found.</div>
        ) : (
          filteredTests.map((test) => {
            const duration = getTestDuration(test)
            return (
              <button
                key={test.id}
                type="button"
                className={`results-sidebar-item ${selectedTestId === test.id ? 'active' : ''}`}
                onClick={() => onSelectTest(test.id)}
              >
                <div className="results-sidebar-item-content">
                  <div className="results-sidebar-item-title">{test.name}</div>
                  <div className="results-sidebar-item-meta">
                    <div className="helper" style={{ fontSize: '11px' }}>
                      {test.problemIds?.length || 0} problem{test.problemIds?.length !== 1 ? 's' : ''}
                    </div>
                    {duration > 0 ? (
                      <div className="helper" style={{ fontSize: '11px' }}>
                        {duration} min
                      </div>
                    ) : null}
                  </div>
                </div>
              </button>
            )
          })
        )}
      </div>
    </aside>
  )
}

export default ResultsSidebar
