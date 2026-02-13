import { Editor, OnMount } from '@monaco-editor/react';
import { useRef } from 'react';
import type * as monaco from 'monaco-editor';

interface MonacoEditorProps {
  value?: string;
  language?: string;
  theme?: 'vs' | 'vs-dark' | 'hc-black';
  height?: string;
  onChange?: (value: string | undefined) => void;
  onMount?: OnMount;
  readOnly?: boolean;
  options?: monaco.editor.IStandaloneEditorConstructionOptions;
}

export const MonacoEditor = ({
  value = '',
  language = 'typescript',
  theme = 'vs-dark',
  height = '100%',
  onChange,
  onMount,
  readOnly = false,
  options = {},
}: MonacoEditorProps) => {
  const editorRef = useRef<monaco.editor.IStandaloneCodeEditor | null>(null);

  const handleEditorDidMount: OnMount = (editor, monaco) => {
    editorRef.current = editor;
    onMount?.(editor, monaco);
  };

  const defaultOptions: monaco.editor.IStandaloneEditorConstructionOptions = {
    minimap: { enabled: true },
    fontSize: 13,
    lineHeight: 19,
    lineNumbers: 'on',
    roundedSelection: false,
    scrollBeyondLastLine: false,
    readOnly,
    automaticLayout: true,
    ...options,
  };

  return (
    <div className="w-full h-full">
      <Editor
        height={height}
        language={language}
        theme={theme}
        value={value}
        onChange={onChange}
        onMount={handleEditorDidMount}
        options={defaultOptions}
      />
    </div>
  );
};




