import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

const style = [
    'prose prose-zinc max-w-none dark:prose-invert',
    'prose-a:text-indigo-600 dark:prose-a:text-indigo-400',
    'prose-blockquote:border-indigo-500 prose-blockquote:font-normal prose-blockquote:not-italic',
    '[&_blockquote_p]:before:content-none [&_blockquote_p]:after:content-none',
    'prose-code:rounded prose-code:bg-zinc-100 prose-code:px-1 prose-code:font-normal dark:prose-code:bg-zinc-800',
    'prose-code:before:content-none prose-code:after:content-none',
    'prose-pre:bg-zinc-100 prose-pre:text-zinc-800 dark:prose-pre:bg-zinc-800 dark:prose-pre:text-zinc-100',
].join(' ');

export default function Markdown({ children, className = '' }: { children: string; className?: string }) {
    return (
        <div className={`${style} ${className}`}>
            <ReactMarkdown remarkPlugins={[remarkGfm]}>{children}</ReactMarkdown>
        </div>
    );
}
