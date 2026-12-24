import type { Component } from 'vue'
import TldrSection from './TldrSection.vue'
import DiagramSection from './DiagramSection.vue'
import ConceptsSection from './ConceptsSection.vue'
import QuizSection from './QuizSection.vue'
import FlashcardsSection from './FlashcardsSection.vue'
import CodeWalkthroughSection from './CodeWalkthroughSection.vue'

// Extensible section registry: add new interactive modules here without touching existing notes.
export const sectionRegistry: Record<string, Component> = {
  tldr: TldrSection,
  diagram: DiagramSection,
  concepts: ConceptsSection,
  code_walkthrough: CodeWalkthroughSection,
  flashcards: FlashcardsSection,
  quiz: QuizSection
}

export function resolveSectionComponent(type: string): Component | null {
  return sectionRegistry[type] ?? null
}
