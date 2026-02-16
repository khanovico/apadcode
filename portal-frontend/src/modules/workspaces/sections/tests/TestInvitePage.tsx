import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useOutletContext, useParams } from 'react-router-dom'
import Button from '@ui/components/Button'
import { useToast } from '@ui/components/ToastContext'
import { PERMISSIONS } from '@consts/permissions'
import { WORKSPACE_ROUTES } from '@consts/routePaths'
import type { Problem, TestTemplate, WorkspaceMembership } from '@modules/workspaces/api'
import { workspaceApi } from '@modules/workspaces/api'
import { hasPermission } from '@modules/workspaces/permissions'
import { useWorkspaceBreadcrumb } from '@modules/workspaces/context/BreadcrumbContext'
import LoadingState from '@ui/components/LoadingState'
import EmailTagInput from './components/EmailTagInput'

type OutletCtx = { workspace: WorkspaceMembership }

const TestInvitePage = () => {
  const { workspace } = useOutletContext<OutletCtx>()
  const { testId } = useParams()
  const navigate = useNavigate()
  const breadcrumb = useWorkspaceBreadcrumb()
  const { push } = useToast()
  const listPath = WORKSPACE_ROUTES.tests(workspace.workspaceId)
  const canManage = useMemo(() => hasPermission(workspace.role, PERMISSIONS.TEST_MANAGE), [workspace.role])

  const [loading, setLoading] = useState(true)
  const [test, setTest] = useState<TestTemplate | null>(null)
  const [problems, setProblems] = useState<Problem[]>([])
  const [emails, setEmails] = useState<string[]>([])
  const [error, setError] = useState<string | null>(null)

  const setBreadcrumbOverride = breadcrumb?.setBreadcrumbOverride

  useEffect(() => {
    if (!workspace.workspaceId || !testId) return

    setLoading(true)
    setError(null)

    Promise.all([
      workspaceApi.getTest(workspace.workspaceId, testId),
      workspaceApi.listProblems(workspace.workspaceId, 1, 200, { latest: true }),
    ])
      .then(([testData, problemsData]) => {
        setTest(testData)
        const problemLookup = new Map(problemsData.items.map((p) => [p.id, p]))
        const testProblems = (testData.problemIds || [])
          .map((id) => problemLookup.get(id))
          .filter(Boolean) as Problem[]
        setProblems(testProblems)
      })
      .catch((err: unknown) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test'
        setError(msg)
        push(msg, 'error')
      })
      .finally(() => setLoading(false))
  }, [workspace.workspaceId, testId, push])

  useEffect(() => {
    if (!setBreadcrumbOverride || !test) return
    setBreadcrumbOverride([
      { label: 'Tests', to: listPath },
      { label: test.name, to: `${listPath}/${testId}` },
      { label: 'Invite to test', to: `${listPath}/${testId}/invite` },
    ])
    return () => setBreadcrumbOverride(null)
  }, [listPath, test, testId, setBreadcrumbOverride])

  const handleAddEmail = (email: string) => {
    setEmails((prev) => [...prev, email])
  }

  const handleRemoveEmail = (email: string) => {
    setEmails((prev) => prev.filter((e) => e !== email))
  }

  const handleValidationError = (message: string) => {
    push(message, 'error')
  }

  const handleSubmit = async (e?: React.FormEvent) => {
    e?.preventDefault()
    if (emails.length === 0) {
      push('Please add at least one email address', 'error')
      return
    }
    if (!testId) {
      push('Test ID is missing', 'error')
      return
    }

    try {
      const response = await workspaceApi.createCandidateInvites(workspace.workspaceId, testId, emails)
      if (response.failed > 0) {
        push(
          `Created ${response.created} invite(s), ${response.failed} failed (may already exist)`,
          response.created > 0 ? 'success' : 'error',
        )
      } else {
        push(`Successfully created ${response.created} invite(s)`, 'success')
      }
      if (response.created > 0) {
        navigate(listPath)
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Failed to create invites'
      push(msg, 'error')
    }
  }

  const totalMinutes = problems.reduce((sum, p) => sum + p.timeLimitMinutes, 0)

  if (loading) {
    return (
      <div className="panel">
        <div className="panel-header">
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>Invite to test</h2>
          <LoadingState message="Loading test information..." variant="inline" />
        </div>
      </div>
    )
  }

  if (!canManage) {
    return (
      <div className="panel">
        <div className="panel-header">
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>Invite to test</h2>
          <p className="helper">You don't have permission to invite candidates to tests.</p>
        </div>
        <div style={{ marginTop: 16 }}>
          <Link className="button ghost small" to={listPath}>
            Back to list
          </Link>
        </div>
      </div>
    )
  }

  if (error || !test) {
    return (
      <div className="panel">
        <div className="panel-header">
          <div className="eyebrow">Tests</div>
          <h2 style={{ margin: '6px 0' }}>Invite to test</h2>
          <p className="helper">{error || 'Test not found'}</p>
        </div>
        <div style={{ marginTop: 16 }}>
          <Link className="button ghost small" to={listPath}>
            Back to list
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div className="panel">
      <div className="panel-header test-editor-header">
        <div className="panel-title">
          <div className="eyebrow">Tests</div>
          <div className="test-editor-title-row">
            <h2 style={{ margin: '6px 0' }}>Invite to test</h2>
            <span className="chip subtle">{totalMinutes} min</span>
          </div>
        </div>
        <div className="editor-actions">
          <Link className="button ghost small" to={listPath}>
            Back to list
          </Link>
        </div>
      </div>

      <div>
        <section className="test-section" style={{ marginTop: 16 }}>
          <div className="test-section-header">
            <div>
              <h3>Test Information</h3>
            </div>
          </div>
          <div className="subtle-card" style={{ marginTop: 12 }}>
            <div style={{ display: 'flex', gap: 24, flexWrap: 'wrap', marginBottom: 12 }}>
              <div>
                <div className="eyebrow">Name</div>
                <strong>{test.name}</strong>
              </div>
              <div>
                <div className="eyebrow">Track</div>
                <span className="chip subtle">{test.track}</span>
              </div>
              <div>
                <div className="eyebrow">Status</div>
                <span className={`chip ${test.status === 'public' ? '' : 'subtle'}`}>
                  {test.status === 'public' ? 'Public' : 'Draft'}
                </span>
              </div>
              <div>
                <div className="eyebrow">Duration</div>
                <strong>{totalMinutes} min</strong>
              </div>
              <div>
                <div className="eyebrow">Problems</div>
                <strong>{problems.length}</strong>
              </div>
            </div>
            {test.description ? (
              <div style={{ marginTop: 12, paddingTop: 12, borderTop: '1px solid var(--border)' }}>
                <div className="eyebrow">Description</div>
                <p className="helper" style={{ marginTop: 4 }}>{test.description}</p>
              </div>
            ) : null}
            {problems.length > 0 ? (
              <div style={{ marginTop: 12, paddingTop: 12, borderTop: '1px solid var(--border)' }}>
                <div className="eyebrow" style={{ marginBottom: 12 }}>Problems ({problems.length})</div>
                <div className="test-problem-list">
                  {problems.map((problem, index) => (
                    <div key={problem.id} className="test-problem-row">
                      <div className="test-problem-body">
                        <div className="test-problem-title">
                          {index + 1}. {problem.title}
                        </div>
                        <div className="helper">
                          {problem.difficulty} · {problem.timeLimitMinutes} min
                        </div>
                        {problem.tags && problem.tags.length > 0 ? (
                          <div style={{ marginTop: 6, display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                            {problem.tags.map((tag) => (
                              <span key={tag} className="chip subtle">
                                {tag}
                              </span>
                            ))}
                          </div>
                        ) : null}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ) : null}
          </div>
        </section>

        <section className="test-section" style={{ marginTop: 24 }}>
          <div className="test-section-header">
            <div>
              <h3>Candidate Emails</h3>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <Button
                type="button"
                variant="primary"
                className="small"
                disabled={emails.length === 0}
                onClick={handleSubmit}
              >
                Send invites
              </Button>
            </div>
          </div>
          <form onSubmit={handleSubmit} style={{ marginTop: 16 }}>
            <label className="field">
              <span>Email addresses</span>
              <EmailTagInput
                emails={emails}
                onAdd={handleAddEmail}
                onRemove={handleRemoveEmail}
                onValidationError={handleValidationError}
              />
              {emails.length === 0 ? <span className="helper">No emails added yet.</span> : null}
            </label>
          </form>
        </section>
      </div>
    </div>
  )
}

export default TestInvitePage
