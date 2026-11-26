import React from 'react';

/**
 * Renderiza formatação inline segura de Markdown:
 * - Código inline (`...`)
 * - Links Markdown ([texto](https://...))
 * - URLs soltas (https://... ou http://...)
 * - Negrito (**...**)
 * - Itálico (*...*)
 */
function renderInline(text: string, keyPrefix: string): React.ReactNode[] {
  const tokenRe =
    /(`[^`]+`|\[[^\]]+\]\(https?:\/\/[^\s)]+\)|\*\*[^*]+\*\*|\*[^*]+\*|https?:\/\/[^\s)]+)/g;

  const nodes: React.ReactNode[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let idx = 0;

  while ((match = tokenRe.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }

    const tok = match[0];
    const key = `${keyPrefix}-${idx++}`;

    if (tok.startsWith('`') && tok.endsWith('`')) {
      nodes.push(
        <code key={key} className="wiki-inline-code">
          {tok.slice(1, -1)}
        </code>
      );
    } else if (tok.startsWith('[')) {
      const m = tok.match(/^\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)$/);
      if (m) {
        nodes.push(
          <a key={key} href={m[2]} target="_blank" rel="noreferrer" className="wiki-link">
            {m[1]}
          </a>
        );
      } else {
        nodes.push(tok);
      }
    } else if (tok.startsWith('http://') || tok.startsWith('https://')) {
      nodes.push(
        <a key={key} href={tok} target="_blank" rel="noreferrer" className="wiki-link">
          {tok}
        </a>
      );
    } else if (tok.startsWith('**') && tok.endsWith('**')) {
      nodes.push(
        <strong key={key}>{renderInline(tok.slice(2, -2), `${key}-b`)}</strong>
      );
    } else if (tok.startsWith('*') && tok.endsWith('*')) {
      nodes.push(<em key={key}>{renderInline(tok.slice(1, -1), `${key}-i`)}</em>);
    } else {
      nodes.push(tok);
    }

    lastIndex = tokenRe.lastIndex;
  }

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }

  return nodes;
}

interface ParsedSection {
  heading?: string;
  bodyLines: string[];
}

function splitSections(markdown: string): ParsedSection[] {
  const lines = markdown.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n');
  const sections: ParsedSection[] = [];
  let current: ParsedSection | null = null;
  let inCodeBlock = false;

  for (const line of lines) {
    if (line.trim().startsWith('```')) {
      inCodeBlock = !inCodeBlock;
    }

    if (!inCodeBlock && /^##\s+/.test(line)) {
      if (current) sections.push(current);
      current = {
        heading: line.replace(/^##\s+/, '').trim(),
        bodyLines: [],
      };
      continue;
    }

    if (!current) {
      if (line.trim() === '') continue;
      current = { bodyLines: [line] };
    } else {
      current.bodyLines.push(line);
    }
  }

  if (current) sections.push(current);
  return sections;
}

function renderBlocks(lines: string[], keyPrefix: string): React.ReactNode[] {
  const elements: React.ReactNode[] = [];
  let i = 0;
  let blockIdx = 0;

  while (i < lines.length) {
    const raw = lines[i];
    const trimmed = raw.trim();

    if (trimmed === '') {
      i++;
      continue;
    }

    // Bloco de código cercado (```)
    if (trimmed.startsWith('```')) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      if (i < lines.length) i++;
      elements.push(
        <pre key={`${keyPrefix}-pre-${blockIdx++}`} className="wiki-code-block">
          <code>{codeLines.join('\n')}</code>
        </pre>
      );
      continue;
    }

    // Títulos (#, ###, ####)
    const headingMatch = trimmed.match(/^(#{1,4})\s+(.+)$/);
    if (headingMatch) {
      const level = headingMatch[1].length;
      const content = renderInline(headingMatch[2], `${keyPrefix}-h-${blockIdx}`);
      const key = `${keyPrefix}-h-${blockIdx++}`;
      if (level === 1) elements.push(<h1 key={key} className="wiki-h1">{content}</h1>);
      else if (level === 2) elements.push(<h2 key={key} className="wiki-h2">{content}</h2>);
      else if (level === 3) elements.push(<h3 key={key} className="wiki-h3">{content}</h3>);
      else elements.push(<h4 key={key} className="wiki-h4">{content}</h4>);
      i++;
      continue;
    }

    // Callout / citação (> ...)
    if (trimmed.startsWith('>')) {
      const quoteLines: string[] = [];
      while (i < lines.length && lines[i].trim().startsWith('>')) {
        quoteLines.push(lines[i].trim().replace(/^>\s?/, ''));
        i++;
      }
      const key = `${keyPrefix}-q-${blockIdx++}`;
      elements.push(
        <blockquote key={key} className="wiki-callout">
          {quoteLines.map((ql, qIdx) => (
            <p key={`${key}-${qIdx}`}>{renderInline(ql, `${key}-${qIdx}`)}</p>
          ))}
        </blockquote>
      );
      continue;
    }

    // Lista numerada (1. ...) com suporte a subitens com marcador (- / *)
    if (/^\d+\.\s+/.test(trimmed)) {
      const items: { text: string; subItems: string[] }[] = [];
      while (i < lines.length) {
        const cur = lines[i];
        const curTrim = cur.trim();
        if (/^\d+\.\s+/.test(curTrim)) {
          items.push({ text: curTrim.replace(/^\d+\.\s+/, ''), subItems: [] });
          i++;
        } else if (/^\s+[-*]\s+/.test(cur) && items.length > 0) {
          items[items.length - 1].subItems.push(curTrim.replace(/^[-*]\s+/, ''));
          i++;
        } else if (curTrim === '') {
          // Para a lista se a próxima linha não vazia não continuar a numeração
          let next = i + 1;
          while (next < lines.length && lines[next].trim() === '') next++;
          if (next < lines.length && (/^\d+\.\s+/.test(lines[next].trim()) || /^\s+[-*]\s+/.test(lines[next]))) {
            i++;
          } else {
            break;
          }
        } else {
          break;
        }
      }
      const key = `${keyPrefix}-ol-${blockIdx++}`;
      elements.push(
        <ol key={key} className="wiki-ol">
          {items.map((item, idx) => (
            <li key={`${key}-${idx}`}>
              <span>{renderInline(item.text, `${key}-${idx}`)}</span>
              {item.subItems.length > 0 && (
                <ul className="wiki-sub-ul">
                  {item.subItems.map((sub, sIdx) => (
                    <li key={`${key}-${idx}-sub-${sIdx}`}>
                      {renderInline(sub, `${key}-${idx}-sub-${sIdx}`)}
                    </li>
                  ))}
                </ul>
              )}
            </li>
          ))}
        </ol>
      );
      continue;
    }

    // Lista com marcadores (- ou *)
    if (/^[-*]\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^[-*]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*]\s+/, ''));
        i++;
      }
      const key = `${keyPrefix}-ul-${blockIdx++}`;
      elements.push(
        <ul key={key} className="wiki-ul">
          {items.map((item, idx) => (
            <li key={`${key}-${idx}`}>{renderInline(item, `${key}-${idx}`)}</li>
          ))}
        </ul>
      );
      continue;
    }

    // Parágrafo comum
    const paraLines: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !lines[i].trim().startsWith('#') &&
      !lines[i].trim().startsWith('>') &&
      !lines[i].trim().startsWith('```') &&
      !/^\d+\.\s+/.test(lines[i].trim()) &&
      !/^[-*]\s+/.test(lines[i].trim())
    ) {
      paraLines.push(lines[i].trim());
      i++;
    }
    const key = `${keyPrefix}-p-${blockIdx++}`;
    elements.push(
      <p key={key} className="wiki-paragraph">
        {renderInline(paraLines.join(' '), key)}
      </p>
    );
  }

  return elements;
}

export const WikiMarkdown: React.FC<{ content: string }> = ({ content }) => {
  const sections = splitSections(content);

  return (
    <div className="wiki-stack">
      {sections.map((section, idx) => (
        <section key={`sec-${idx}`} className="card wiki-section-card">
          {section.heading && (
            <h2 className="wiki-section-title">
              {renderInline(section.heading, `sec-${idx}-title`)}
            </h2>
          )}
          <div className="wiki-section-body">
            {renderBlocks(section.bodyLines, `sec-${idx}`)}
          </div>
        </section>
      ))}
    </div>
  );
};
