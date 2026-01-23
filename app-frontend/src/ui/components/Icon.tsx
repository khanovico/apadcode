import previewSvg from '@/assets/icons/preview.svg?raw'
import editSvg from '@/assets/icons/edit.svg?raw'

type IconName = 'preview' | 'edit'

type Props = {
  name: IconName
  className?: string
}

const icons: Record<IconName, string> = {
  preview: previewSvg,
  edit: editSvg,
}

const Icon = ({ name, className }: Props) => {
  const classes = ['icon', className].filter(Boolean).join(' ')
  return <span className={classes} dangerouslySetInnerHTML={{ __html: icons[name] }} />
}

export default Icon
