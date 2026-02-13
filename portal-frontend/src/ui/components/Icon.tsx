import cancelSvg from '@/assets/icons/cancel.svg?raw'
import chevronDownSvg from '@/assets/icons/chevron-down.svg?raw'
import chevronUpSvg from '@/assets/icons/chevron-up.svg?raw'
import copySvg from '@/assets/icons/copy.svg?raw'
import editSvg from '@/assets/icons/edit.svg?raw'
import inviteSvg from '@/assets/icons/invite.svg?raw'
import moonSvg from '@/assets/icons/moon.svg?raw'
import playSvg from '@/assets/icons/play.svg?raw'
import previewSvg from '@/assets/icons/preview.svg?raw'
import searchSvg from '@/assets/icons/search.svg?raw'
import speakerSvg from '@/assets/icons/speaker.svg?raw'
import sunSvg from '@/assets/icons/sun.svg?raw'
import trashSvg from '@/assets/icons/trash.svg?raw'

type IconName =
  | 'preview'
  | 'edit'
  | 'play'
  | 'speaker'
  | 'chevron-up'
  | 'chevron-down'
  | 'trash'
  | 'invite'
  | 'search'
  | 'cancel'
  | 'copy'
  | 'sun'
  | 'moon'

type Props = {
  name: IconName
  className?: string
}

const icons: Record<IconName, string> = {
  preview: previewSvg,
  edit: editSvg,
  play: playSvg,
  speaker: speakerSvg,
  'chevron-up': chevronUpSvg,
  'chevron-down': chevronDownSvg,
  trash: trashSvg,
  invite: inviteSvg,
  search: searchSvg,
  cancel: cancelSvg,
  copy: copySvg,
  sun: sunSvg,
  moon: moonSvg,
}

const Icon = ({ name, className }: Props) => {
  const classes = ['icon', className].filter(Boolean).join(' ')
  return <span className={classes} dangerouslySetInnerHTML={{ __html: icons[name] }} />
}

export default Icon
