import MDEditor from '@uiw/react-md-editor'

type Props = {
  content?: string
}

const MarkdownBlock = ({ content }: Props) => {
  const trimmed = content?.trim()
  if (!trimmed) return null

  return <MDEditor.Markdown className="markdown-preview" source={trimmed} />
}

export default MarkdownBlock
