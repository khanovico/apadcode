import { useEffect, useMemo, useState } from 'react'
import { useLocation, useOutletContext } from 'react-router-dom'
import Dropdown from '@ui/components/Dropdown'
import { useToast } from '@ui/components/ToastContext'
import { type TestTemplate, type WorkspaceMembership, workspaceApi } from '@modules/workspaces/api'
import ResultsSidebar from './components/ResultsSidebar'
import InvitesTable, { InvitesTableState } from './components/InvitesTable'

type OutletCtx = { workspace: WorkspaceMembership }
type ResultsListLocationState = {
  selectedTestId?: string
  invitesState?: InvitesTableState
}

const ResultsListPage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const location = useLocation()
  const locationState = location.state as ResultsListLocationState | null
  const [selectedTestId, setSelectedTestId] = useState<string | null>(null)
  const [tests, setTests] = useState<TestTemplate[]>([])
  const [testsLoading, setTestsLoading] = useState(false)
  const { push } = useToast()

  useEffect(() => {
    if (!selectedTestId && locationState?.selectedTestId) {
      setSelectedTestId(locationState.selectedTestId)
    }
  }, [locationState?.selectedTestId, selectedTestId])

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

  useEffect(() => {
    document.body.classList.add('results-scroll-lock')
    return () => document.body.classList.remove('results-scroll-lock')
  }, [])

  const testOptions = tests.map((test) => ({ label: test.name, value: test.id }))
  const selectedTest = useMemo(() => tests.find((test) => test.id === selectedTestId) || null, [tests, selectedTestId])
  const selectedTestName = selectedTest?.name || ''
  const selectedTestStatus = selectedTest?.status || 'draft'

  return (
    <div className="results-layout results-layout-fixed">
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
          <InvitesTable
            key={selectedTestId}
            workspaceId={workspace.workspaceId}
            testId={selectedTestId}
            testName={selectedTestName}
            testStatus={selectedTestStatus}
            initialState={locationState?.invitesState}
            workspace={workspace}
          />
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
