function escapeHtml(raw: string): string {
    return raw
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

function formatInline(escaped: string): string {
    // Inline code first using placeholders so code contents aren't formatted further.
    const codes: string[] = [];
    let text = escaped.replace(/`([^`\n]+)`/g, (_match, code: string) => {
        const idx = codes.length;
        codes.push(
            `<code class="rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-[0.85em] text-indigo-700 dark:bg-zinc-800 dark:text-indigo-300">${code}</code>`,
        );
        return `@@LARGOCODE${idx}@@`;
    });

    // Safe http/https markdown links only.
    text = text.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, (_match, label: string, url: string) => {
        return `<a href="${url}" target="_blank" rel="noopener noreferrer" class="font-medium text-indigo-600 underline underline-offset-2 hover:text-indigo-500 dark:text-indigo-400">${label}</a>`;
    });

    // Bold and italic.
    text = text.replace(
        /\*\*([^*\n]+)\*\*/g,
        '<strong class="font-semibold text-zinc-900 dark:text-zinc-100">$1</strong>',
    );
    text = text.replace(/\*([^*\n]+)\*/g, '<em>$1</em>');

    // Highlight @mentions.
    text = text.replace(
        /(^|[^a-zA-Z0-9._%+-])@([a-zA-Z0-9._-]+)/g,
        '$1<span class="rounded bg-indigo-50 px-1 py-0.5 font-medium text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300">@$2</span>',
    );

    return text.replace(/@@LARGOCODE(\d+)@@/g, (_m, i: string) => codes[Number(i)] ?? '');
}

/**
 * Safely renders a focused Markdown subset to HTML.
 * All raw input is HTML-escaped before any Markdown tokens are transformed.
 */
export function renderMarkdown(input: string): string {
    if (!input) return '';

    const normalized = input.replace(/\r\n/g, '\n');
    const blocks: string[] = [];
    const fencePattern = /```[\w-]*\n?([\s\S]*?)```/g;
    let lastIndex = 0;
    let match: RegExpExecArray | null;

    while ((match = fencePattern.exec(normalized)) !== null) {
        if (match.index > lastIndex) {
            blocks.push(renderTextBlock(normalized.slice(lastIndex, match.index)));
        }
        const code = escapeHtml(match[1].replace(/\n$/, ''));
        blocks.push(
            `<pre class="my-2 overflow-x-auto rounded-lg bg-zinc-950 p-3 font-mono text-xs leading-relaxed text-zinc-100"><code>${code}</code></pre>`,
        );
        lastIndex = fencePattern.lastIndex;
    }

    if (lastIndex < normalized.length) {
        blocks.push(renderTextBlock(normalized.slice(lastIndex)));
    }

    return blocks.filter(Boolean).join('');
}

function renderTextBlock(chunk: string): string {
    const lines = chunk.split('\n');
    const out: string[] = [];
    let listType: 'ul' | 'ol' | null = null;

    const closeList = () => {
        if (listType) {
            out.push(`</${listType}>`);
            listType = null;
        }
    };

    for (const rawLine of lines) {
        const line = rawLine.trimEnd();
        const escaped = escapeHtml(line);

        if (line.trim() === '') {
            closeList();
            continue;
        }

        const headingMatch = line.match(/^(#{1,3})\s+(.*)$/);
        if (headingMatch) {
            closeList();
            const level = headingMatch[1].length;
            const cls =
                level === 1
                    ? 'mt-2 mb-1 text-base font-semibold text-zinc-900 dark:text-zinc-100'
                    : level === 2
                      ? 'mt-2 mb-1 text-sm font-semibold text-zinc-900 dark:text-zinc-100'
                      : 'mt-1.5 mb-0.5 text-xs font-semibold uppercase tracking-wide text-zinc-600 dark:text-zinc-300';
            out.push(`<h${level} class="${cls}">${formatInline(escapeHtml(headingMatch[2]))}</h${level}>`);
            continue;
        }

        const ulMatch = line.match(/^\s*[-*]\s+(.*)$/);
        if (ulMatch) {
            if (listType !== 'ul') {
                closeList();
                out.push('<ul class="my-1.5 list-disc space-y-0.5 pl-5">');
                listType = 'ul';
            }
            out.push(`<li>${formatInline(escapeHtml(ulMatch[1]))}</li>`);
            continue;
        }

        const olMatch = line.match(/^\s*\d+\.\s+(.*)$/);
        if (olMatch) {
            if (listType !== 'ol') {
                closeList();
                out.push('<ol class="my-1.5 list-decimal space-y-0.5 pl-5">');
                listType = 'ol';
            }
            out.push(`<li>${formatInline(escapeHtml(olMatch[1]))}</li>`);
            continue;
        }

        closeList();
        out.push(`<p class="my-1 leading-relaxed">${formatInline(escaped)}</p>`);
    }

    closeList();
    return out.join('');
}
