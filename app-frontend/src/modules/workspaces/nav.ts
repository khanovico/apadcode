export type WorkspaceNavItem = {
  label: string
  to: string
  exact?: boolean
  children?: WorkspaceNavItem[]
}

export const buildWorkspaceNav = (slug: string): WorkspaceNavItem[] => {
  const base = slug ? `/${slug}` : '/'
  return [
    { label: 'Dashboard', to: `${base}`, exact: true },
    { label: 'Users', to: `${base}/users` },
    {
      label: 'Problems',
      to: `${base}/problems`,
      children: [
        { label: 'List', to: `${base}/problems/list` },
        { label: 'Editor', to: `${base}/problems/editor` },
      ],
    },
    { label: 'Tests', to: `${base}/tests` },
    { label: 'Invites', to: `${base}/invites` },
    { label: 'Results', to: `${base}/results` },
    { label: 'Settings', to: `${base}/settings` },
  ]
}
