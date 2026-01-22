import { PropsWithChildren, ReactNode } from 'react'

type DrawerProps = {
  title?: string
  open: boolean
  onClose: () => void
  actions?: ReactNode
  actionsClassName?: string
  header?: ReactNode
  bodyClassName?: string
}

const Drawer = ({ title, open, onClose, actions, actionsClassName = '', header, bodyClassName = '', children }: PropsWithChildren<DrawerProps>) => {
  return (
    <div className={`drawer ${open ? 'open' : ''}`}>
      <div className="drawer-backdrop" onClick={onClose} />
      <aside className="drawer-panel">
        {header ? <header className="drawer-header">{header}</header> : null}
        <div className={`drawer-body ${bodyClassName}`}>{children}</div>
        {actions ? <div className={`drawer-actions ${actionsClassName}`}>{actions}</div> : null}
      </aside>
    </div>
  )
}

export default Drawer
