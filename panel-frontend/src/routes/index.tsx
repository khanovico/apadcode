import { createBrowserRouter } from 'react-router-dom';
import { HomePage, PanelPage, TestResultPage } from '../pages';

export const router = createBrowserRouter([
  {
    path: '/panel',
    element: <PanelPage />,
  },
  {
    path: '/test-result',
    element: <TestResultPage />,
  },
  {
    path: '/',
    element: <HomePage />,
  },
  {
    path: '/:inviteCode',
    element: <HomePage />,
  },
]);
