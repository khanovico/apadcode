import { ReactNode } from 'react';

interface ParsedLine {
  type: 'h1' | 'h2' | 'list' | 'paragraph' | 'break';
  content: string;
  key: number;
}

export const parseProblemText = (text: string): ParsedLine[] => {
  return text.split('\n').map((line, index) => {
    if (line.startsWith('# ')) {
      return {
        type: 'h1',
        content: line.substring(2),
        key: index,
      };
    }
    if (line.startsWith('## ')) {
      return {
        type: 'h2',
        content: line.substring(3),
        key: index,
      };
    }
    if (line.startsWith('- ') || /^\d+\./.test(line)) {
      return {
        type: 'list',
        content: line,
        key: index,
      };
    }
    if (line.trim() === '') {
      return {
        type: 'break',
        content: '',
        key: index,
      };
    }
    return {
      type: 'paragraph',
      content: line,
      key: index,
    };
  });
};

export const renderParsedProblem = (parsedLines: ParsedLine[]): ReactNode[] => {
  return parsedLines.map((line) => {
    switch (line.type) {
      case 'h1':
        return (
          <h1 key={line.key} className="text-2xl font-bold mb-4 mt-6 first:mt-0">
            {line.content}
          </h1>
        );
      case 'h2':
        return (
          <h2 key={line.key} className="text-xl font-semibold mb-3 mt-4">
            {line.content}
          </h2>
        );
      case 'list':
        return (
          <div key={line.key} className="ml-4 mb-2">
            {line.content}
          </div>
        );
      case 'break':
        return <br key={line.key} />;
      case 'paragraph':
      default:
        return (
          <p key={line.key} className="mb-2">
            {line.content}
          </p>
        );
    }
  });
};

