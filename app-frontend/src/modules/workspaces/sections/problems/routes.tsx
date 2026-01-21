import { Route } from 'react-router-dom'
import ProblemsListPage from './ProblemsListPage'
import ProblemEditorPage from './ProblemEditorPage'

export const problemRoutes = (
  <Route path="problems">
    <Route index element={<ProblemsListPage />} />
    <Route path="list" element={<ProblemsListPage />} />
    <Route path="editor">
      <Route index element={<ProblemEditorPage />} />
      <Route path=":problemId" element={<ProblemEditorPage />} />
    </Route>
    <Route path="new" element={<ProblemEditorPage />} />
    <Route path=":problemId" element={<ProblemEditorPage />} />
  </Route>
)
