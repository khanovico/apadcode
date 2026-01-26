import { useEffect, useState } from 'react'
import { useOutletContext } from 'react-router-dom'
import { TestTemplate, WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import { useToast } from '@ui/components/ToastContext'
import Dropdown from '@ui/components/Dropdown'
import ResultsSidebar from './components/ResultsSidebar'
import InvitesTable from './components/InvitesTable'

type OutletCtx = { workspace: WorkspaceMembership }

const ResultsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const [selectedTestId, setSelectedTestId] = useState<string | null>(null)
  const [tests, setTests] = useState<TestTemplate[]>([])
  const [testsLoading, setTestsLoading] = useState(false)
  const { push } = useToast()

  useEffect(() => {
    if (!workspace.workspaceId) return
    setTestsLoading(true)
    workspaceApi
      .listTests(workspace.workspaceId, 1, 200, {})
      .then((res) => setTests(res.items))
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load tests'
        push(msg, 'error')
      })
      .finally(() => setTestsLoading(false))
  }, [workspace.workspaceId, push])

  const testOptions = tests.map((test) => ({
    label: test.name,
    value: test.id,
  }))

  return (
    <div className="results-layout">
      <ResultsSidebar
        tests={tests}
        loading={testsLoading}
        selectedTestId={selectedTestId}
        onSelectTest={setSelectedTestId}
        workspaceId={workspace.workspaceId}
      />
      <div className="results-main">
        <div className="results-mobile-selector">
          <Dropdown
            value={selectedTestId || ''}
            onChange={(val) => setSelectedTestId(val || null)}
            options={[{ label: 'Select a test...', value: '' }, ...testOptions]}
            placeholder="Select a test..."
          />
        </div>
        {selectedTestId ? (
          <InvitesTable workspaceId={workspace.workspaceId} testId={selectedTestId} workspace={workspace} />
        ) : (
          <div className="panel">
            <div className="panel-header">
              <div>
                <div className="eyebrow">Results</div>
                <h2 style={{ margin: '6px 0' }}>Interview results</h2>
                <p className="helper">Select a test from the sidebar to view candidate invites and their status.</p>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default ResultsListPage
