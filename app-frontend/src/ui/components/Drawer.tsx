import { PropsWithChildren, ReactNode } from 'react'

type DrawerProps = {
  title?: string
  open: boolean
  onClose: () => void
  actions?: ReactNode
  actionsClassName?: string
  header?: ReactNode
  bodyClassName?: string
  modal?: boolean
  className?: string
}

const Drawer = ({
  title,
  open,
  onClose,
  actions,
  actionsClassName = '',
  header,
  bodyClassName = '',
  modal = true,
  className = '',
  children,
}: PropsWithChildren<DrawerProps>) => {
  const wrapperClassName = ['drawer', open ? 'open' : '', modal ? '' : 'non-modal', className]
    .filter(Boolean)
    .join(' ')

  return (
    <div className={wrapperClassName}>
      {modal ? <div className="drawer-backdrop" onClick={onClose} /> : null}
      <aside className="drawer-panel">
        {header ? <header className="drawer-header">{header}</header> : null}
        <div className={`drawer-body ${bodyClassName}`}>{children}</div>
        {actions ? <div className={`drawer-actions ${actionsClassName}`}>{actions}</div> : null}
      </aside>
    </div>
  )
}

export default Drawer
