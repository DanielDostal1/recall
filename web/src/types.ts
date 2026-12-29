import type activities from './activities/registry.json'

export interface Note {
  id: string
  title: string
  body: string
  pdf?: boolean
}

export interface Lesson {
  id: string
  title: string
  objective: string
  reading: string
  question: string
  check?: string
  activity?: keyof typeof activities
  tags: string[]
  cards?: { question: string; answer: string }[]
  quiz?: { question: string; choices: string[]; correct: number; explanation: string }[]
}

export interface Path {
  id: string
  title: string
  goal: string
  language?: string
  sources: string[]
  lessons: Lesson[]
}

export type Mode = 'teach' | 'cards' | 'quiz'
export interface Attempt {
  id: string
  path: string
  lesson: string
  mode: Mode
  index: number
  question: string
  answer: string
  feedback: string
  tutor: string
  date: string
  due?: string
  rating?: string
  review?: boolean
}

export interface Interview {
  id: string
  subject: string
  turns: {
    question: string
    answer: string
    reported: string
    evidence: string
    gap: string
    explanation: string
  }[]
}

export interface Vault {
  name: string
  revision: string
  paths: Path[]
  sources: Note[]
  tutors: Note[]
  record: {
    tutor: string
    attempts: Attempt[]
    interviews: Interview[]
    discussions?: { lesson: string; tutor: string; question: string; reply: string }[]
  }
}
