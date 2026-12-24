import type {
  CodeWalkthroughPayload,
  ConceptsPayload,
  DiagramPayload,
  FlashcardsPayload,
  Note,
  QuizPayload,
  TldrPayload
} from '@/types/note'

export function exportNoteToMarkdown(note: Note): string {
  const lines: string[] = [
    `# ${note.title}`,
    '',
    `> 来源：[${note.source_domain}](${note.source_url})  `,
    `> 标签：${note.tags.map((t) => `\`#${t}\``).join(' ')} · 预计阅读 ${note.reading_minutes} 分钟`,
    ''
  ]

  for (const sec of note.sections) {
    if (sec.type === 'tldr') {
      const p = sec.payload as TldrPayload
      lines.push(`## ${sec.nav_label}`, '', `**${p.headline}**`, '')
      for (const item of p.takeaways || []) {
        lines.push(`- ${item}`)
      }
      lines.push('')
    } else if (sec.type === 'diagram') {
      const p = sec.payload as DiagramPayload
      lines.push(`## ${sec.nav_label}`, '')
      if (p.caption) lines.push(`_${p.caption}_`, '')
      lines.push('```mermaid', p.code, '```', '')
    } else if (sec.type === 'concepts') {
      const p = sec.payload as ConceptsPayload
      lines.push(`## ${sec.nav_label}`, '')
      for (const item of p.items || []) {
        lines.push(`### ${item.title}`, '', item.summary, '')
        for (const pt of item.points || []) {
          lines.push(`- ${pt}`)
        }
        if (item.code) {
          lines.push('', '```', item.code, '```')
        }
        if (item.table && item.table.headers?.length) {
          lines.push('', `| ${item.table.headers.join(' | ')} |`)
          lines.push(`| ${item.table.headers.map(() => '---').join(' | ')} |`)
          for (const row of item.table.rows || []) {
            lines.push(`| ${row.join(' | ')} |`)
          }
        }
        if (item.links?.length) {
          lines.push('')
          for (const lk of item.links) {
            lines.push(`- [${lk.label}](${lk.url})${lk.note ? `：${lk.note}` : ''}`)
          }
        }
        if (item.tip) {
          lines.push('', `> ${item.tip}`)
        }
        lines.push('')
      }
    } else if (sec.type === 'code_walkthrough') {
      const p = sec.payload as CodeWalkthroughPayload
      lines.push(`## ${sec.nav_label}`, '')
      if (p.summary) lines.push(p.summary, '')
      for (const tab of p.tabs || []) {
        lines.push(`### ${tab.label}`, '')
        lines.push('```' + (tab.language || ''), tab.code, '```', '')
        for (const step of tab.steps || []) {
          lines.push(`- **${step.title}**（L${step.lines[0]}-L${step.lines[1]}）：${step.note}`)
        }
        lines.push('')
      }
    } else if (sec.type === 'flashcards') {
      const p = sec.payload as FlashcardsPayload
      lines.push(`## ${sec.nav_label}`, '')
      for (const card of p.cards || []) {
        lines.push(`- **Q${card.tag ? ` [${card.tag}]` : ''}**：${card.front}`)
        lines.push(`  - **A**：${card.back}`)
      }
      lines.push('')
    } else if (sec.type === 'quiz') {
      const p = sec.payload as QuizPayload
      lines.push(`## ${sec.nav_label}`, '')
      p.questions.forEach((q, idx) => {
        if (q.kind === 'scenario' && (q.title || q.context)) {
          lines.push(`${idx + 1}. **[实战决策] ${q.title || ''}**`)
          if (q.context) lines.push(`   > ${q.context}`)
          lines.push(`   - **问题**：${q.question}`)
        } else {
          lines.push(`${idx + 1}. **${q.question}**`)
        }
        q.options.forEach((opt) => lines.push(`   - ${opt}`))
        lines.push(`   - 答案解析：${q.explanation}`, '')
      })
    }
  }

  return lines.join('\n').trim() + '\n'
}
